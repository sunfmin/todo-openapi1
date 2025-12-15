# Research: Simple Todo System

**Feature Branch**: `001-simple-todo`
**Date**: 2024-12-15

## Technology Decisions

### API Framework: OpenAPI with oapi-codegen

**Decision**: Use OpenAPI 3.0 specification with oapi-codegen for Go code generation.

**Rationale**:
- Simple REST API without gRPC requirements
- oapi-codegen generates type-safe Go structs and server interfaces
- StrictServerInterface provides compile-time type checking
- Native JSON serialization (no protojson needed)
- Simpler toolchain than Protobuf for REST-only APIs

**Alternatives Considered**:
- Protobuf: Overkill for simple REST API, adds unnecessary complexity
- Hand-written structs: Loses schema-first benefits, no contract validation

### Database: PostgreSQL with GORM

**Decision**: Use PostgreSQL 15+ with GORM ORM.

**Rationale**:
- Constitution requires PostgreSQL for integration testing
- GORM provides simple CRUD operations
- AutoMigrate handles schema management
- testcontainers-go provides isolated test databases

**Alternatives Considered**:
- SQLite: Not suitable for production, different behavior than PostgreSQL
- Raw SQL: More boilerplate, loses migration benefits

### ID Generation: UUID

**Decision**: Use UUID v4 for todo item identifiers.

**Rationale**:
- Globally unique without coordination
- Safe for distributed systems (future-proofing)
- Standard format, easy to validate

**Alternatives Considered**:
- Auto-increment integers: Exposes ordering, less secure
- ULID: Unnecessary complexity for simple system

### Validation Strategy

**Decision**: Validate in service layer, not handlers.

**Rationale**:
- Constitution Principle X requires all validation in services
- Handlers only decode/encode, call services, write responses
- Centralized validation logic, reusable across transports

**Validation Rules**:
- Title: Required, non-empty after trimming, max 500 characters
- Completed: Optional, defaults to false

## No Clarifications Needed

All requirements from the specification are clear:
- CRUD operations for todos (create, read, update, delete)
- Todo entity: id, title, completed
- No authentication required (simple system)
- OpenAPI 3.0 specification required
