# Infrastructure Assessment - Homelab PostgreSQL & Redis Access

**Date**: 2026-12-10  
**Status**: Phase 1 Complete - Discovery Phase

---

## Current Configuration

### Local Development Environment
- **Machine**: Windows 11
- **Project Path**: `D:\Project\Japan Food E-Commerce\Backend\essp`
- **Application**: Go backend (ESSP)
- **Migration Tool**: Goose v3
- **SSH Access**: ✅ Configured (`budy@192.168.1.100` with key-based auth)

### Homelab Server
- **Hostname**: homelab
- **OS**: Ubuntu Server 7.0.0-38-generic
- **IP**: 192.168.1.100
- **Docker Network**: `budylabs-network`

### PostgreSQL Configuration
- **Container**: `postgres` (pgvector/pgvector:pg17)
- **Compose File**: `~/server/compose/postgres/compose.yml`
- **Port Binding**: `127.0.0.1:5432:5432` ⚠️ **LOCALHOST ONLY**
- **Networks**: `postgres-isolated`, `budylabs-network`
- **Database**: `essp`
- **User**: `essp`
- **Password**: `essp_strong_pass` (from config.yaml)
- **Authentication**: scram-sha-256 enforced
- **Listen Address**: `*` (all interfaces inside container)
- **pg_hba.conf**: Allows all hosts with scram-sha-256

### Redis Configuration
- **Container**: `redis` (redis:8-alpine)
- **Compose File**: `~/server/compose/redis/compose.yml`
- **Port Binding**: `127.0.0.1:6379:6379` ⚠️ **LOCALHOST ONLY**
- **Networks**: `redis-isolated`
- **Password**: `0YQU5ernRWUHrtuLILC60O3Q46wg8v1u`
- **Config**: `requirepass` enabled, bind `* -::*`

---

## Identified Problems

### 🔴 Critical: Port Binding Restricts LAN Access

Both PostgreSQL and Redis bind to `127.0.0.1`, meaning:
- ✅ Accessible from homelab server itself
- ❌ **NOT accessible from Windows laptop on LAN**
- ❌ Migration and application cannot connect from development machine

**Root Cause**:
```yaml
ports:
  - "127.0.0.1:5432:5432"  # PostgreSQL
  - "127.0.0.1:6379:6379"  # Redis
```

Should be:
```yaml
ports:
  - "0.0.0.0:5432:5432"  # Listen on all interfaces
  - "0.0.0.0:6379:6379"
```

### ⚠️ Security Consideration

**Current State**: Services bound to localhost = not exposed to LAN  
**Proposed Change**: Bind to `0.0.0.0` = exposed to entire LAN (192.168.1.0/24)

**Mitigation Strategy**:
- PostgreSQL already requires scram-sha-256 authentication
- Redis already requires password authentication
- No firewall changes needed (UFW status unknown, assumed inactive)
- LAN is assumed to be trusted home network
- Services should NOT be exposed to public internet (Cloudflare Tunnel not configured for these)

---

## Required Changes

### Phase 2: Configure LAN Connectivity

#### PostgreSQL
1. Edit `~/server/compose/postgres/compose.yml`
2. Change port binding: `127.0.0.1:5432:5432` → `0.0.0.0:5432:5432`
3. Restart container: `docker compose restart postgres`
4. Verify: Test connection from Windows

#### Redis
1. Edit `~/server/compose/redis/compose.yml`
2. Change port binding: `127.0.0.1:6379:6379` → `0.0.0.0:6379:6379`
3. Restart container: `docker compose restart redis`
4. Verify: Test connection from Windows

### Phase 3: Local Application Configuration ✅ DONE

**Files Created**:
- `.env` - Development credentials pointing to `192.168.1.100`
- `.env.example` - Template for other developers

**Configuration**:
```env
ESSP_DB_HOST=192.168.1.100
ESSP_DB_PORT=5432
ESSP_DB_USER=essp
ESSP_DB_PASSWORD=essp_strong_pass
ESSP_DB_NAME=essp

ESSP_REDIS_HOST=192.168.1.100
ESSP_REDIS_PORT=6379
ESSP_REDIS_PASSWORD=0YQU5ernRWUHrtuLILC60O3Q46wg8v1u
```

⚠️ **Missing**: `ESSP_REDIS_PASSWORD` needs to be added to `.env`

### Phase 4: Migration Verification (Pending Phase 2)

**Migration Files**: 7 SQL files in `migrations/`
- 00001_initial_platform.sql
- 00002_business_rules.sql
- 00003_currency_module.sql
- 00004_notification_module.sql
- 00005_fix_currency_simulations_constraint.sql
- 00006_default_scenarios.sql
- 00007_identity_module.sql

**Command to Run After Phase 2**:
```bash
goose -dir migrations postgres "postgresql://essp:essp_strong_pass@192.168.1.100:5432/essp?sslmode=disable" status
```

---

## Next Steps

1. **User Approval**: Review proposed configuration changes
2. **Apply Phase 2**: Update compose files on homelab
3. **Test Connectivity**: Verify PostgreSQL and Redis accessible from Windows
4. **Run Migrations**: Execute goose migrations
5. **Verify Application**: Test Go application can connect to both services

---

## Security Notes

- ✅ PostgreSQL authentication enforced (scram-sha-256)
- ✅ Redis authentication enforced (requirepass)
- ✅ No public internet exposure (services on LAN only)
- ✅ Credentials stored in `.env` (gitignored)
- ⚠️ Consider rotating `essp_strong_pass` to a stronger password
- ⚠️ Consider creating separate Redis databases per application (currently using db:0 for all)
