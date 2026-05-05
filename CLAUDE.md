# Semaphore UI - LTU Custom Fork

This is a fork of semaphoreui/semaphore for an internal POC at LTU.

## Architecture
- Backend: Go (api/, db/, services/)
- Frontend: Vue 3 (web/src/)
- DB: MySQL (config in config.json, dev port 3307)

## Custom feature being built
Adding a "Clients" tab in project dashboard showing:
- Client name (from inventory hosts)
- Current version running on each client
- Available update version (from GitHub repo tags)

## Conventions
- All custom code uses prefix `ltu_` for DB tables and `Ltu` for Go types
- Custom files use suffix `_ltu.go` to mark them clearly for upstream merge
- Frontend custom components in web/src/components/ltu/

## Out of scope
- Do NOT modify existing core features
- Do NOT change global routing logic
- Always ask before making changes outside ltu_/Ltu scope
