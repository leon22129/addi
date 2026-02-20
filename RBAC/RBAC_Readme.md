# ADDI RBAC Implementation Guide

## Overview

The ADDI (Automated Dual-Direction Interpreter) project implements a sophisticated Role-Based Access Control (RBAC) system that combines traditional role-based permissions with bitwise operations for efficient permission checking. This document provides a comprehensive understanding of how our RBAC system works.

## Core Architecture

### Database Models

Our RBAC system is built around 5 main database entities:

| Entity | Purpose | Key Fields |
|--------|---------|------------|
| `RBAC_USERS` | User accounts | `username`, `password`, `permissions` |
| `RBAC_ROLES` | Role definitions | `role_name` |
| `RBAC_PAGES` | Application pages/resources | `page_name`, `bit_index` |
| `RBAC_ROLES_DETAIL` | Role-to-page permission mappings | `role_id`, `page_id`, `crud_value` |
| `RBAC_USERS_DETAIL` | User-specific permissions | `user_id`, `detail_type`, `permission` |

### RBACController

The `RBACController` serves as the central management component for:

- User authentication and JWT token generation
- Password encryption/decryption using AES-256-GCM
- RESTful API endpoints for RBAC management
- Web interface serving for administration

## Permission System Architecture

### Two-Level Bitwise Permission Model

Our system uses a clever bitwise approach with two levels:

#### Level 1: CRUD Operations (Bits 1-4)

```go
const (
    READ    int64 = 1 << iota // 1 (0001)
    CREATE                    // 2 (0010)
    UPDATE                    // 4 (0100)
    DELETE                    // 8 (1000)
)
```

#### Level 2: Page/Resource Identification (Bits 5-64)

Each application page gets a unique bit position:

```go
// Examples of pages in our system:
var pages = []string{
    "asr_engines", "clients", "countrys", "all_countries",
    "dialects", "directorys", "language_maps", "siptrunks",
    "subclients", "translation_engines", "translation_maps",
    "tts-engine", "vendors"
}

// Each page gets assigned: PageBitPositions[page] = 1 << (i + 4)
```

### User Permission Storage

```go
type RBAC_USERS struct {
    ID           string `gorm:"primaryKey"`
    Username     string `gorm:"uniqueIndex"`
    EmailAddress string
    Password     string // AES-256-GCM encrypted
    Permissions  int64  // All permissions encoded as bits
    // ... audit fields
}
```

The `Permissions` field is a single `int64` containing **all user permissions encoded as bits**.

### Role Definition Structure

```go
type Role struct {
    CanRead   int64 // Pages user can read
    CanCreate int64 // Pages user can create on
    CanUpdate int64 // Pages user can update on
    CanDelete int64 // Pages user can delete on
}
```

## Pre-defined Roles

### Admin Role
- **Permissions**: Full access to all pages and operations
- **Implementation**: All bits set to 1

### Editor Role
- **Base**: Read access to all pages
- **Extra**: Create users, Update/Delete messages, Update info

### Viewer Role
- **Limited**: Read-only access to logs and dashboard

### Guest Role
- **Restrictions**: No permissions (all bits = 0)

## Authentication Flow

### JWT-Based Authentication

```go
type CustomClaims struct {
    Username     string `json:"username"`
    Permissions  int64  `json:"permissions"`
    jwt.RegisteredClaims
}
```

### Login Process

1. **User Credentials**: Username/password submitted to `POST /addi/v1/auth/login`
2. **Password Verification**: AES-256-GCM decryption to verify password
3. **JWT Generation**: Token created with user's combined permissions
4. **Token Expiry**: 1-hour expiration time
5. **Response**: JWT token returned to client

## Password Security Implementation

### Encryption Method
AES-256-GCM (not hashing!)

### Storage Format
`base64([32-byte key][nonce + ciphertext])`

### Security Features
- Unique key and nonce for each password
- Authenticated encryption prevents tampering
- Full decryption required for verification

## Authorization Middleware

### JWTMiddleware Process

```go
func (x *TranslationServer) JWTMiddleware(next router.Handle) router.Handle {
    // 1. Extract JWT token from Authorization header
    // 2. Validate token signature and expiration
    // 3. Extract user claims (username, permissions)
    // 4. Map URL path to page name (/users -> "user")
    // 5. Map HTTP method to CRUD permission:
    //    GET -> READ, POST -> CREATE, PUT/PATCH -> UPDATE, DELETE -> DELETE
    // 6. Execute permission check: hasPermission(claims.Permissions, pageName, requiredPermission)
    // 7. Allow/Deny request based on result
}
```

### Request-to-Permission Mapping

| HTTP Method | Required Permission | Bit Value |
|-------------|-------------------|-----------|
| GET | READ | 1 |
| POST | CREATE | 2 |
| PUT/PATCH | UPDATE | 4 |
| DELETE | DELETE | 8 |

## Permission Checking Algorithm

### Core Algorithm

```go
func hasPermission(rolePermission int64, pageName string, requiredPermission int64) bool {
    // 1. Get page bit position
    pageBit := PageBitPositions[pageName] // e.g., 1 << 8 for "users"
    
    // 2. Combine page + CRUD permission
    requiredCheck := pageBit | requiredPermission // e.g., (1<<8) | READ
    
    // 3. Check if user has ALL required bits set
    return (rolePermission & requiredCheck) == requiredCheck
}
```

### Example Scenario

**User Request**: `GET /users` (Read users page)

**Step-by-step Check**:
1. **Page Mapping**: `/users` → `"user"` page
2. **Method Mapping**: `GET` → `READ` permission (bit 1)
3. **Page Bit**: Assume "user" page is at position 8 → `1 << 8` = 256
4. **Required Check**: `256 | 1` = 257
5. **User Check**: `(userPermissions & 257) == 257`
6. **Result**: Allow if true, Deny if false

## Bitwise Operation Benefits

- **Performance**: Single bitwise operation vs. database queries
- **Scalability**: Can handle up to 60 pages (64-bit - 4 CRUD bits)
- **Atomic**: All permissions checked in one operation
- **Memory Efficient**: All permissions in single int64

## Management Features

### RESTful API Endpoints

#### Authentication
- `POST /addi/v1/auth/login` - User login endpoint

#### Users Management
- `GET /addi/v1/auth/users` - List users
- `POST /addi/v1/auth/users` - Create user
- `PUT /addi/v1/auth/users/:id` - Update user
- `DELETE /addi/v1/auth/users/:id` - Delete user

#### Roles Management
- `GET /addi/v1/auth/roles` - List roles
- `POST /addi/v1/auth/roles` - Create role
- `PUT /addi/v1/auth/roles/:id` - Update role
- `DELETE /addi/v1/auth/roles/:id` - Delete role

#### Pages Management
- `GET /addi/v1/auth/pages` - List pages
- `POST /addi/v1/auth/pages` - Create page
- `PUT /addi/v1/auth/pages/:id` - Update page
- `DELETE /addi/v1/auth/pages/:id` - Delete page

#### User Details Management
- `GET /addi/v1/auth/user-details` - List user details
- `POST /addi/v1/auth/user-details` - Create user detail
- `PUT /addi/v1/auth/user-details/:id` - Update user detail
- `DELETE /addi/v1/auth/user-details/:id` - Delete user detail

#### Role Details Management
- `GET /addi/v1/auth/role-details` - List role details
- `POST /addi/v1/auth/role-details` - Create role detail
- `PUT /addi/v1/auth/role-details/:id` - Update role detail
- `DELETE /addi/v1/auth/role-details/:id` - Delete role detail

### Web Administration Interface

#### Available Pages
- `/webauth/` - Main dashboard
- `/webauth/index.html` - Main dashboard
- `/webauth/users.html` - User management
- `/webauth/roles.html` - Role management
- `/webauth/pages.html` - Page/resource management

#### JavaScript Components
- `users.js` - User management functionality
- `roles.js` - Role management functionality
- `pages.js` - Page management functionality

## Auto-Setup Features

### Database Migration
- Automatic table creation on startup
- Schema updates handled automatically

### Default Admin User

**Trigger**: No users exist in database **Created User**:
- **Username**: `admin`
- **Password**: `admin`
- **Permissions**: `math.MaxInt64` (all bits set = full access)

⚠️ **Security Note**: Change default admin credentials immediately in production!

## Integration Points

### Application Integration

**Configuration Flag**: `IsRBAC` - Enable/disable RBAC system

**Protected Resources**:
- All REST API endpoints
- Web administration pages
- File serving endpoints

**Permission Requirements**:
- Each endpoint mapped to specific page
- HTTP method determines required CRUD permission
- User must have both page access AND operation permission

## Development Considerations

### Adding New Pages

1. Add page name to `pages` array
2. System automatically assigns bit position
3. Update role definitions if needed
4. Test permission assignments

### Modifying Permissions

1. Use `GrantPermission()` and `RevokePermission()` functions
2. Update role definitions in code
3. Consider migration scripts for existing users
4. Test thoroughly before deployment

## Security Considerations

### Strengths
- **Strong Encryption**: AES-256-GCM for passwords
- **JWT Security**: Signed tokens with expiration
- **Principle of Least Privilege**: Default deny approach
- **Audit Trail**: Full tracking of changes
- **Fine-grained Control**: Page-level + operation-level permissions

### Recommendations
- **Change Default Credentials**: Update admin user immediately
- **Token Management**: Implement token refresh mechanism
- **Password Policy**: Enforce strong passwords
- **Regular Audits**: Monitor permission changes
- **HTTPS Only**: Ensure all communication is encrypted

## Troubleshooting Guide

### Common Issues

#### "Unauthorized" Errors
- Check JWT token format: `Bearer <token>`
- Verify token hasn't expired (1-hour limit)
- Confirm token signature is valid

#### "Forbidden" Errors
- User lacks required permission for page
- HTTP method doesn't match user's CRUD permissions
- Page not found in PageBitPositions map

#### Login Failures
- Verify username exists in database
- Check password encryption/decryption process
- Confirm database connectivity

### Debug Commands

#### Check User Permissions
```sql
SELECT username, permissions FROM rbac_users WHERE username = 'target_user';
```

#### View Page Bit Positions
```go
// In application logs, PageBitPositions map is populated during setup
```

#### Validate JWT Token
Use JWT debugging tools to decode and verify token structure.

## Performance Metrics

### Expected Performance
- **Permission Check**: < 1ms (single bitwise operation)
- **JWT Validation**: < 5ms (signature verification)
- **Database Queries**: Minimal (cached permissions in JWT)

### Scalability Limits
- **Maximum Pages**: 60 (64-bit integer limit)
- **Concurrent Users**: Limited by JWT validation performance
- **Database Load**: Minimal during normal operation (auth only)

## Future Enhancements

### Potential Improvements

1. **Token Refresh**: Implement refresh token mechanism
2. **Role Hierarchy**: Add inheritance between roles
3. **Dynamic Permissions**: Runtime permission modifications
4. **Audit Logging**: Enhanced tracking of permission usage
5. **Multi-tenancy**: Tenant-specific permission isolation

This RBAC implementation provides enterprise-grade access control suitable for ADDI's multi-tenant voice translation service architecture, ensuring secure and efficient permission management across all system components.