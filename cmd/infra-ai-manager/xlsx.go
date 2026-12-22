//go:build gui

package main

import (
	"archive/zip"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io"
	"math"
	"path"
	"strconv"
	"strings"
	"time"
	"unicode"
)

type ImportBundle struct {
	Servers      []Server
	Applications []Application
	Warnings     []string
}

type workbookSheet struct {
	Name string
	Path string
}

func readWorkbook(pathname string) (ImportBundle, error) {
	archive, err := zip.OpenReader(pathname)
	if err != nil {
		return ImportBundle{}, fmt.Errorf("Failed to open the workbook")
	}
	defer archive.Close()
	files := make(map[string]*zip.File, len(archive.File))
	for _, file := range archive.File {
		files[file.Name] = file
	}
	workbookXML, err := readZipEntry(files, "xl/workbook.xml")
	if err != nil {
		return ImportBundle{}, fmt.Errorf("Workbook is missing Excel worksheet definitions")
	}
	relationshipXML, err := readZipEntry(files, "xl/_rels/workbook.xml.rels")
	if err != nil {
		return ImportBundle{}, fmt.Errorf("Workbook is missing worksheet relationships")
	}
	relationships, err := parseWorkbookRelationships(strings.NewReader(relationshipXML))
	if err != nil {
		return ImportBundle{}, fmt.Errorf("Failed to read worksheet relationships")
	}
	sheets, err := parseWorkbookSheets(strings.NewReader(workbookXML), relationships)
	if err != nil {
		return ImportBundle{}, fmt.Errorf("Failed to read the worksheet list")
	}
	sharedStrings := []string(nil)
	if sharedXML, readErr := readZipEntry(files, "xl/sharedStrings.xml"); readErr == nil {
		sharedStrings, err = parseSharedStrings(strings.NewReader(sharedXML))
		if err != nil {
			return ImportBundle{}, fmt.Errorf("Failed to read the workbook text index")
		}
	}
	bundle := ImportBundle{}
	for _, sheet := range sheets {
		if strings.Contains(sheet.Name, "服务器") {
			rowsXML, readErr := readZipEntry(files, sheet.Path)
			if readErr != nil {
				return ImportBundle{}, fmt.Errorf("Failed to read the server worksheet")
			}
			rows, parseErr := parseSheetRows(strings.NewReader(rowsXML), sharedStrings)
			if parseErr != nil {
				return ImportBundle{}, fmt.Errorf("Failed to parse the server worksheet")
			}
			servers, warnings, parseErr := parseServerRows(rows)
			if parseErr != nil {
				return ImportBundle{}, parseErr
			}
			bundle.Servers = servers
			bundle.Warnings = append(bundle.Warnings, warnings...)
		}
		if strings.Contains(sheet.Name, "应用") {
			rowsXML, readErr := readZipEntry(files, sheet.Path)
			if readErr != nil {
				return ImportBundle{}, fmt.Errorf("Failed to read the application worksheet")
			}
			rows, parseErr := parseSheetRows(strings.NewReader(rowsXML), sharedStrings)
			if parseErr != nil {
				return ImportBundle{}, fmt.Errorf("Failed to parse the application worksheet")
			}
			applications, warnings, parseErr := parseApplicationRows(rows)
			if parseErr != nil {
				return ImportBundle{}, parseErr
			}
			bundle.Applications = applications
			bundle.Warnings = append(bundle.Warnings, warnings...)
		}
	}
	if len(bundle.Servers) == 0 && len(bundle.Applications) == 0 {
		return ImportBundle{}, fmt.Errorf("The workbook contains no server or application inventory worksheet")
	}
	serverIDs := make(map[string]bool, len(bundle.Servers))
	for _, server := range bundle.Servers {
		serverIDs[server.ID] = true
	}
	for _, application := range bundle.Applications {
		if application.ServerID != "" && !serverIDs[application.ServerID] {
			bundle.Warnings = append(bundle.Warnings, fmt.Sprintf("Application %q references a server ID absent from the workbook. It will be skipped when importing.", application.Name))
		}
	}
	return bundle, nil
}

func readZipEntry(files map[string]*zip.File, name string) (string, error) {
	file := files[name]
	if file == nil {
		return "", fmt.Errorf("missing archive entry")
	}
	reader, err := file.Open()
	if err != nil {
		return "", err
	}
	defer reader.Close()
	data, err := io.ReadAll(io.LimitReader(reader, 32*1024*1024))
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func parseWorkbookRelationships(reader io.Reader) (map[string]string, error) {
	decoder := xml.NewDecoder(reader)
	relationships := make(map[string]string)
	for {
		token, err := decoder.Token()
		if err == io.EOF {
			return relationships, nil
		}
		if err != nil {
			return nil, err
		}
		start, ok := token.(xml.StartElement)
		if !ok || start.Name.Local != "Relationship" {
			continue
		}
		var id, target string
		for _, attribute := range start.Attr {
			switch attribute.Name.Local {
			case "Id":
				id = attribute.Value
			case "Target":
				target = attribute.Value
			}
		}
		if id != "" && target != "" {
			relationships[id] = target
		}
	}
}

func parseWorkbookSheets(reader io.Reader, relationships map[string]string) ([]workbookSheet, error) {
	decoder := xml.NewDecoder(reader)
	var sheets []workbookSheet
	for {
		token, err := decoder.Token()
		if err == io.EOF {
			return sheets, nil
		}
		if err != nil {
			return nil, err
		}
		start, ok := token.(xml.StartElement)
		if !ok || start.Name.Local != "sheet" {
			continue
		}
		var name, relationshipID string
		for _, attribute := range start.Attr {
			switch attribute.Name.Local {
			case "name":
				name = attribute.Value
			case "id":
				relationshipID = attribute.Value
			}
		}
		target := relationships[relationshipID]
		if name == "" || target == "" {
			continue
		}
		if strings.HasPrefix(target, "/") {
			target = strings.TrimPrefix(target, "/")
		} else {
			target = path.Clean(path.Join("xl", target))
		}
		sheets = append(sheets, workbookSheet{Name: name, Path: target})
	}
}

func parseSharedStrings(reader io.Reader) ([]string, error) {
	decoder := xml.NewDecoder(reader)
	var values []string
	var current strings.Builder
	inString := false
	inText := false
	for {
		token, err := decoder.Token()
		if err == io.EOF {
			return values, nil
		}
		if err != nil {
			return nil, err
		}
		switch value := token.(type) {
		case xml.StartElement:
			if value.Name.Local == "si" {
				inString = true
				current.Reset()
			}
			if inString && value.Name.Local == "t" {
				inText = true
			}
		case xml.CharData:
			if inString && inText {
				current.Write([]byte(value))
			}
		case xml.EndElement:
			if value.Name.Local == "t" {
				inText = false
			}
			if value.Name.Local == "si" {
				values = append(values, current.String())
				inString = false
				inText = false
			}
		}
	}
}

func parseSheetRows(reader io.Reader, sharedStrings []string) (map[int]map[int]string, error) {
	decoder := xml.NewDecoder(reader)
	rows := make(map[int]map[int]string)
	rowNumber := 0
	column := 0
	cellType := ""
	cellValue := strings.Builder{}
	capture := ""
	inCell := false
	for {
		token, err := decoder.Token()
		if err == io.EOF {
			return rows, nil
		}
		if err != nil {
			return nil, err
		}
		switch value := token.(type) {
		case xml.StartElement:
			switch value.Name.Local {
			case "row":
				rowNumber = parsePositiveInt(attribute(value, "r"))
				if rowNumber > 0 && rows[rowNumber] == nil {
					rows[rowNumber] = make(map[int]string)
				}
			case "c":
				inCell = true
				cellType = attribute(value, "t")
				column = columnNumber(attribute(value, "r"))
				cellValue.Reset()
			case "v":
				if inCell {
					capture = "value"
				}
			case "t":
				if inCell {
					capture = "text"
				}
			}
		case xml.CharData:
			if inCell && capture != "" {
				cellValue.Write([]byte(value))
			}
		case xml.EndElement:
			switch value.Name.Local {
			case "v", "t":
				capture = ""
			case "c":
				if inCell && rowNumber > 0 && column > 0 {
					cell := cellValue.String()
					if cellType == "s" {
						index, parseErr := strconv.Atoi(cell)
						if parseErr == nil && index >= 0 && index < len(sharedStrings) {
							cell = sharedStrings[index]
						}
					}
					rows[rowNumber][column] = cell
				}
				inCell = false
				capture = ""
			case "row":
				rowNumber = 0
			}
		}
	}
}

func attribute(element xml.StartElement, localName string) string {
	for _, attribute := range element.Attr {
		if attribute.Name.Local == localName {
			return attribute.Value
		}
	}
	return ""
}

func columnNumber(reference string) int {
	column := 0
	for _, letter := range reference {
		if letter < 'A' || letter > 'Z' {
			break
		}
		column = column*26 + int(letter-'A'+1)
	}
	return column
}

func parsePositiveInt(value string) int {
	parsed, err := strconv.Atoi(value)
	if err != nil || parsed <= 0 {
		return 0
	}
	return parsed
}

func normalizedHeader(value string) string {
	var normalized strings.Builder
	for _, character := range strings.ToLower(strings.TrimSpace(value)) {
		if unicode.IsLetter(character) || unicode.IsDigit(character) {
			normalized.WriteRune(character)
		}
	}
	return normalized.String()
}

func headerRow(rows map[int]map[int]string, isApplication bool) (int, map[string]int, error) {
	for rowNumber := 1; rowNumber <= 60; rowNumber++ {
		cells := rows[rowNumber]
		if cells == nil {
			continue
		}
		headers := make(map[string]int)
		for column, value := range cells {
			headers[normalizedHeader(value)] = column
		}
		idHeader := "id"
		nameHeader := "名称"
		if isApplication {
			idHeader = "应用id"
			nameHeader = "应用名称"
		}
		hasName := headers[nameHeader] > 0
		if !isApplication {
			hasName = findHeader(headers, func(value string) bool { return strings.Contains(value, "英文") && strings.Contains(value, "名称") }) > 0 &&
				findHeader(headers, func(value string) bool { return strings.Contains(value, "中文") && strings.Contains(value, "名称") }) > 0
		}
		if headers[idHeader] > 0 && hasName {
			return rowNumber, headers, nil
		}
	}
	return 0, nil, fmt.Errorf("%s", map[bool]string{true: "Application header row not found", false: "Server header row not found"}[isApplication])
}

func findHeader(headers map[string]int, match func(string) bool) int {
	for header, column := range headers {
		if match(header) {
			return column
		}
	}
	return 0
}

func cellValue(row map[int]string, column int) string {
	if column == 0 {
		return ""
	}
	return strings.TrimSpace(row[column])
}

func excelDate(value string) string {
	serial, err := strconv.ParseFloat(value, 64)
	if err != nil || math.IsNaN(serial) || math.IsInf(serial, 0) || serial < 1 || serial > 2958465 {
		return value
	}
	wholeDays := int64(math.Floor(serial))
	return time.Date(1899, 12, 30, 0, 0, 0, 0, time.UTC).AddDate(0, 0, int(wholeDays)).Format("2006-01-02")
}

func parseServerRows(rows map[int]map[int]string) ([]Server, []string, error) {
	headerNumber, headers, err := headerRow(rows, false)
	if err != nil {
		return nil, nil, err
	}
	columns := map[string]int{
		"id": headers["id"], "status": headers["状态"], "type": headers["类型"],
		"name_en": findHeader(headers, func(value string) bool { return strings.Contains(value, "英文") && strings.Contains(value, "名称") }),
		"name_zh": findHeader(headers, func(value string) bool { return strings.Contains(value, "中文") && strings.Contains(value, "名称") }),
		"purpose": headers["用途"], "primary_ip_type": findHeader(headers, func(value string) bool {
			return strings.Contains(value, "主要ip类型") || strings.Contains(value, "主ip类型")
		}), "owner": headers["负责人"],
		"provider": findHeader(headers, func(value string) bool {
			return strings.Contains(value, "服务商") || strings.Contains(value, "厂商")
		}),
		"region": headers["地区机房"], "rack_position": headers["机柜位置"],
		"serial_number": headers["序列号"], "mac_address": headers["mac地址"], "purchase_warranty_info": headers["采购与保修信息"],
		"host_server_id": findHeader(headers, func(value string) bool { return strings.HasPrefix(value, "宿主机id") }),
		"public_ipv4":    headers["公网ipv4"], "public_ipv6": headers["公网ipv6"], "private_ip": headers["内网ip"],
		"operating_system": headers["操作系统"], "os_version": headers["系统版本"],
		"cpu": findHeader(headers, func(value string) bool { return strings.HasPrefix(value, "cpu核心") }),
		"cpu_model": findHeader(headers, func(value string) bool {
			return strings.Contains(value, "cpu型号") || strings.Contains(value, "处理器型号")
		}),
		"memory_mb":       findHeader(headers, func(value string) bool { return strings.HasPrefix(value, "内存") }),
		"disk_gb":         findHeader(headers, func(value string) bool { return strings.HasPrefix(value, "磁盘总大小") }),
		"backup_location": findHeader(headers, func(value string) bool { return strings.Contains(value, "备份位置") }),
		"last_verified":   headers["最后核验日期"], "notes": headers["备注"],
	}
	var servers []Server
	var warnings []string
	if findHeader(headers, func(value string) bool { return strings.Contains(value, "ai临时测试密码") }) > 0 {
		warnings = append(warnings, "AI temporary test-password fields will not be imported. The original workbook will not be modified.")
	}
	seen := make(map[string]bool)
	for rowNumber := headerNumber + 1; rowNumber <= maxRow(rows); rowNumber++ {
		row := rows[rowNumber]
		id := cellValue(row, columns["id"])
		if id == "" {
			continue
		}
		if seen[id] {
			warnings = append(warnings, fmt.Sprintf("Server ID %q is duplicated in the workbook. Duplicate rows were skipped.", id))
			continue
		}
		seen[id] = true
		nameEn, nameZh := cellValue(row, columns["name_en"]), cellValue(row, columns["name_zh"])
		server := Server{
			Environment: cellValue(row, headers["环境"]), Tags: splitResourceTags(cellValue(row, headers["标签"])),
			ID: id, NameEn: nameEn, NameZh: nameZh, Status: cellValue(row, columns["status"]),
			Type: cellValue(row, columns["type"]), Purpose: cellValue(row, columns["purpose"]),
			Owner: cellValue(row, columns["owner"]), Provider: cellValue(row, columns["provider"]),
			Region: cellValue(row, columns["region"]), RackPosition: cellValue(row, columns["rack_position"]),
			SerialNumber: cellValue(row, columns["serial_number"]), MACAddress: cellValue(row, columns["mac_address"]),
			PurchaseWarrantyInfo: cellValue(row, columns["purchase_warranty_info"]),
			PrimaryIPType:        cellValue(row, columns["primary_ip_type"]), HostServerID: cellValue(row, columns["host_server_id"]),
			PublicIPv4: cellValue(row, columns["public_ipv4"]), PublicIPv6: cellValue(row, columns["public_ipv6"]),
			PrivateIP: cellValue(row, columns["private_ip"]), OperatingSystem: cellValue(row, columns["operating_system"]),
			OSVersion: cellValue(row, columns["os_version"]), CPU: cellValue(row, columns["cpu"]), CPUModel: cellValue(row, columns["cpu_model"]),
			MemoryMB: cellValue(row, columns["memory_mb"]), DiskGB: cellValue(row, columns["disk_gb"]),
			BackupLocation: cellValue(row, columns["backup_location"]),
			LastVerified:   excelDate(cellValue(row, columns["last_verified"])), Notes: cellValue(row, columns["notes"]),
		}
		server.References, err = parseImportedReferences(cellValue(row, headers["资料引用"]))
		if err != nil {
			return nil, nil, err
		}
		if server.NameEn == "" || server.NameZh == "" || server.PrimaryIPType == "" {
			warnings = append(warnings, fmt.Sprintf("Server ID %q is missing bilingual names or a primary IP type. It will be skipped when importing.", id))
			continue
		}
		servers = append(servers, server)
	}
	return servers, warnings, nil
}

func parseApplicationRows(rows map[int]map[int]string) ([]Application, []string, error) {
	headerNumber, headers, err := headerRow(rows, true)
	if err != nil {
		return nil, nil, err
	}
	columns := map[string]int{
		"id": headers["应用id"], "name": headers["应用名称"], "status": headers["状态"],
		"purpose": headers["用途"], "server_id": headers["所属服务器id"], "url": headers["域名或访问地址"],
		"port": headers["对外端口"], "admin_username": headers["应用管理员账号"],
		"admin_secret":    findHeader(headers, func(value string) bool { return strings.Contains(value, "应用管理员密码") }),
		"deployment_mode": headers["部署方式"], "platform": findHeader(headers, func(value string) bool { return strings.HasPrefix(value, "平台镜像版本") }),
		"data_directory": headers["数据目录"], "config_directory": headers["配置目录"],
		"dependencies": headers["数据库或关键依赖"], "backup_method": findHeader(headers, func(value string) bool { return strings.HasPrefix(value, "备份方式") }),
		"auto_update": headers["自动更新"], "runbook": findHeader(headers, func(value string) bool {
			return strings.Contains(value, "部署脚本") || strings.Contains(value, "运行手册")
		}),
		"last_verified": headers["最后核验日期"], "notes": headers["备注"],
	}
	var applications []Application
	var warnings []string
	seen := make(map[string]bool)
	for rowNumber := headerNumber + 1; rowNumber <= maxRow(rows); rowNumber++ {
		row := rows[rowNumber]
		id := cellValue(row, columns["id"])
		if id == "" {
			continue
		}
		if seen[id] {
			warnings = append(warnings, fmt.Sprintf("Application ID %q is duplicated in the workbook. Duplicate rows were skipped.", id))
			continue
		}
		seen[id] = true
		application := Application{
			Environment: cellValue(row, headers["环境"]), Tags: splitResourceTags(cellValue(row, headers["标签"])),
			BackupLocation: cellValue(row, headers["备份位置"]),
			ID:             id, Name: cellValue(row, columns["name"]), Status: cellValue(row, columns["status"]),
			Purpose: cellValue(row, columns["purpose"]), ServerID: cellValue(row, columns["server_id"]),
			URL: cellValue(row, columns["url"]), Port: cellValue(row, columns["port"]),
			AdminUsername: cellValue(row, columns["admin_username"]), AdminSecret: cellValue(row, columns["admin_secret"]),
			DeploymentMode: cellValue(row, columns["deployment_mode"]), Platform: cellValue(row, columns["platform"]),
			DataDirectory: cellValue(row, columns["data_directory"]), ConfigDirectory: cellValue(row, columns["config_directory"]),
			Dependencies: cellValue(row, columns["dependencies"]), BackupMethod: cellValue(row, columns["backup_method"]),
			AutoUpdate: cellValue(row, columns["auto_update"]), Runbook: cellValue(row, columns["runbook"]),
			LastVerified: excelDate(cellValue(row, columns["last_verified"])), Notes: cellValue(row, columns["notes"]),
		}
		application.References, err = parseImportedReferences(cellValue(row, headers["资料引用"]))
		if err != nil {
			return nil, nil, err
		}
		if application.Name == "" {
			warnings = append(warnings, fmt.Sprintf("Application ID %q is missing a name. It will be skipped when importing.", id))
			continue
		}
		applications = append(applications, application)
	}
	return applications, warnings, nil
}

func parseImportedReferences(value string) ([]ResourceReference, error) {
	if strings.TrimSpace(value) == "" {
		return nil, nil
	}
	var references []ResourceReference
	if err := json.Unmarshal([]byte(value), &references); err != nil {
		return nil, fmt.Errorf("Invalid reference JSON in the workbook")
	}
	if _, _, err := normalizeResourceDetails("", nil, references); err != nil {
		return nil, err
	}
	return references, nil
}

func maxRow(rows map[int]map[int]string) int {
	maximum := 0
	for rowNumber := range rows {
		if rowNumber > maximum {
			maximum = rowNumber
		}
	}
	return maximum
}
