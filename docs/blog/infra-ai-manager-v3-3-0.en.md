---
title: "Infra AI Manager v3: A Local, Governed Infrastructure Inventory for AI Workflows"
slug: "infra-ai-manager-v3-3-0"
date: "2026-12-22T20:52:18+08:00"
excerpt: "Infra AI Manager v3 turns a local server and application inventory into a workspace-aware, read-only MCP information source with scoped credential access and practical desktop controls."
tags:
  - infrastructure management
  - server inventory
  - application inventory
  - Windows desktop
  - SQLite
  - MCP
  - Codex
  - Claude Desktop
  - AI operations
  - workspace isolation
  - credential authorization
  - local-first software
---

# Infra AI Manager v3: A Local, Governed Infrastructure Inventory for AI Workflows

## Overview

Infrastructure work often starts with a list of servers, applications, addresses, deployment notes and connection methods. That list becomes harder to trust when several environments, projects and AI clients need to use it at the same time. Infra AI Manager v3 treats the inventory as a local workspace with explicit ownership, controlled sharing and a predictable path from discovery to action.

The desktop application manages the inventory and backups. A separate MCP executable opens the selected SQLite database read-only and gives AI clients structured access to permitted metadata. Credential retrieval remains a separate, temporary authorization step. Remote sessions remain the responsibility of separately authorized tools.

## One inventory, clear workspace boundaries

Version 3 introduces a workspace model that keeps personal, company and project inventories distinct. Each workspace has its own database, description, backups and credential grants. The GUI header shows the current workspace and its description. The entire control opens workspace management, where users can create a workspace, register an existing directory, switch between inventories and generate the matching MCP configuration.

The executable-adjacent `config.json` stores workspace IDs, directory registrations, language preference and display preferences. The database stores the workspace description and inventory records. A GUI window can switch its active workspace, while an already running MCP process remains fixed to the workspace it opened at startup. This makes the connected inventory visible and prevents an unnoticed GUI switch from changing an Agent's data source.

## A practical inventory for servers and applications

Server and application records hold the details needed during daily operations. Names, purposes, addresses, providers, operating systems, deployment information, dependencies and runbooks stay together with the record. Environments and tags provide an additional classification layer. A server can be marked `production` and tagged `finance` or `database`. An application can use its own environment and tags while remaining linked to its server.

Local file and folder references can be attached to a record. Each reference has a label, path and individual MCP-sharing setting. References remain local by default. An explicitly shared reference exposes path metadata through operational MCP results. The application backup location is a separate field and remains inside the desktop inventory boundary.

The GUI supports native path selection, Excel import, daily backups, restore validation and database-backed editing locks. If two windows edit the same record, the lock owner is checked in the same transaction as the write. A stale page cannot silently overwrite a newer editor. An abandoned lock can be taken over through an explicit confirmation flow.

## Search that follows the user's memory

Users rarely remember an infrastructure record exactly. The v3 search experience accepts case-insensitive fragments and matches every whitespace-separated term across permitted fields. Terms can match different fields, so `prod finance` can find a record with `Production` as its environment and `Finance` as its tag.

Word terms from four to 128 letters or digits tolerate one insertion, deletion, replacement or adjacent transposition. A query such as `prodution` can still find `production`. Short terms and punctuation use literal substring matching. Environment and tag filters narrow results by complete values while ignoring case.

The same model is available in server and application lists, the AI authorization page, the local API, MCP tools and the one-shot CLI. GUI results highlight matches and identify fields that supplied a hidden match. MCP search results retain the existing JSON contract and return an empty array when nothing matches.

## MCP gives Agents a reliable discovery path

An Agent starts by confirming the workspace with `get_workspace`. It can then use `list_servers` or `list_applications` for an overview, and `search_servers` or `search_applications` for operational details. Search can combine remembered fragments with exact, case-insensitive environment and tag filters. Application queries can also be limited by `server_id`.

When a query returns several records, the Agent inspects IDs, names, environments, tags and relationships before choosing a resource. Credential tools prefer an exact resource ID. When no record matches, the Agent shortens the query or relaxes a filter rather than guessing.

Metadata queries do not require a credential code. Credential access requires a temporary desktop-issued code whose scope includes the requested server or application. Each MCP process keeps its own unlock state, so a new session or restarted process reuses the active user-provided code through `unlock_credentials`. The response includes the fixed expiry time and recovery instructions. Private notes, private access methods and excluded inventory fields remain unavailable after authorization.

This workflow gives an Agent enough context to locate the right resource while keeping discovery, authorization and remote execution as separate steps.

## Local control with AI-ready information

Infra AI Manager v3 is designed for teams that want AI assistance without moving their infrastructure inventory into a hosted control plane. SQLite, backups, configuration and WebView2 data remain local to the installation and workspace. MCP reads the database without modifying it. The desktop app remains the place where records, backup behavior, workspace identity and credential scope are managed.

The result is a practical division of responsibility. Humans maintain the source of operational truth and decide which credentials can be read. Agents can search permitted metadata, explain the inventory and request the next authorized tool. Remote tools execute sessions only when their own authorization allows it.

## Start with the inventory you already have

Download the Windows amd64 release, keep `infra-ai-manager.exe` and `infra-ai-manager-mcp.exe` together, open the intended workspace and copy its generated MCP configuration. Existing schema 20 inventories can be opened directly. New users can start with the executable-adjacent `data/` workspace and add servers, applications and workspace descriptions from the GUI.

Infra AI Manager v3 is a foundation for dependable infrastructure context. It combines a local inventory, explicit workspace identity, recoverable editing behavior, useful search and a constrained MCP interface so AI workflows begin with the right information and the right boundaries.
