# Kratos Fiber Layout

An opinionated Go project layout that combines the robust engineering capabilities of [Go-Kratos](https://github.com/go-kratos/kratos) with the high-performance [Fiber](https://github.com/gofiber/fiber) web framework, designed to build scalable Modular Monoliths with a clear path to microservices.

## Features

- Modular Monolith Architecture
- Microservices Ready
- Scalable
- High-Performance
- Easy to Understand and Maintain

## Project Structure

```
kratos-fiber-layout/
├── cmd/                           # Application entrypoints
│   ├── main.go                    # Main application entry point
│   ├── wire_gen.go                # Dependency injection generated code
│   └── wire.go                    # Dependency injection setup
├── configs/                       # Configuration files
│   ├── config.prod.yaml           # Production configuration
│   └── config.yaml                # Development configuration
├── internal/                      # Private application code
│   ├── biz/                       # Business logic layer
│   │   ├── biz.go                 # Business logic initialization
│   │   └── greeting/              # Greeting business logic
│   │       └── greeting.go        # Greeting business implementation
│   ├── domain/                    # Domain layer (DDD)
│   │   ├── entity/                # Domain entities
│   │   │   └── ent/               # Ent ORM generated code
│   │   │       ├── client.go      # Database client
│   │   │       ├── ent.go         # Ent client initialization
│   │   │       ├── generate.go    # Code generation directives
│   │   │       ├── greeting/      # Greeting entity models
│   │   │       ├── migrate/       # Database migrations
│   │   │       ├── schema/        # Entity schemas
│   │   │       └── tx.go          # Transaction utilities
│   │   └── repo/                  # Repository interfaces
│   │       └── greeting.go        # Greeting repository interface
│   ├── dto/                       # Data Transfer Objects
│   │   └── greeting/              # Greeting DTOs
│   │       ├── dto.go             # DTO definitions
│   │       └── requests.go        # Request DTOs
│   ├── server/                    # Server layer
│   │   ├── middlewares/           # HTTP middlewares
│   │   │   └── jwt_middleware.go  # JWT authentication middleware
│   │   ├── routers/               # Route handlers
│   │   │   └── greeting.go        # Greeting API routes
│   │   └── server.go              # HTTP server setup
│   ├── service/                   # Service layer
│   │   ├── greeting/              # Greeting service
│   │   │   └── greeting.go        # Greeting service implementation
│   │   └── service.go             # Service layer initialization
│   └── vo/                        # Value Objects/View Objects
│       └── greeting/              # Greeting view objects
│           └── vo.go              # View object definitions
├── pkg/                           # Public packages
│   ├── config/                    # Configuration management
│   ├── data/                      # Data layer utilities
│   ├── datetime/                  # Date/time utilities
│   ├── enums/                     # Enumeration definitions
│   │   ├── greeting.go            # Greeting enums
│   │   └── response_code_enum.go  # Response code enums
│   ├── logger/                    # Logging utilities
│   ├── response/                  # HTTP response utilities
│   ├── utils/                     # General utilities
│   └── validation/                # Validation utilities
├── scripts/                       # Database scripts
│   └── create_greeting_table.sql  # Database schema
├── logs/                          # Application logs
│   ├── app/                       # Application logs
│   ├── data/                      # Data operation logs
│   ├── greeting/                  # Greeting module logs
│   └── server/                    # Server logs
├── docker-compose.dev.yml         # Development Docker Compose
├── Dockerfile                     # Docker configuration
├── Makefile                       # Build automation
├── go.mod                         # Go module definition
└── go.sum                         # Go module checksums
```

### Architecture Overview

This project follows a **Clean Architecture** pattern with Domain-Driven Design (DDD) principles, structured as follows:

#### 1. **cmd/** - Application Entrypoints

- Contains the main application entry point and dependency injection setup
- Uses [Google Wire](https://github.com/google/wire) for dependency injection code generation

#### 2. **internal/** - Private Application Code

- **biz/**: Business logic layer implementing use cases
- **domain/**: Domain layer containing entities and repository interfaces
  - **entity/**: Domain entities using [Ent ORM](https://entgo.io/)
  - **repo/**: Repository interfaces for data access abstraction
- **dto/**: Data Transfer Objects for API communication
- **server/**: HTTP server layer with Fiber framework
  - **middlewares/**: HTTP middlewares (JWT, CORS, etc.)
  - **routers/**: Route handlers mapping URLs to business logic
- **service/**: Service layer implementing repository interfaces
- **vo/**: Value Objects for data presentation

#### 3. **pkg/** - Public Packages

- Reusable packages that can be imported by other projects
- Contains utilities for configuration, logging, validation, etc.

#### 4. **Infrastructure Components**

- **configs/**: YAML configuration files for different environments
- **scripts/**: Database schema and migration scripts
- **logs/**: Structured logging with separate log files per module
- **Docker & Makefile**: Containerization and build automation

### Key Technologies

- **[Go-Kratos](https://github.com/go-kratos/kratos)**: Microservices framework providing engineering capabilities
- **[Fiber](https://github.com/gofiber/fiber)**: High-performance web framework for HTTP server
- **[Ent](https://entgo.io/)**: Entity framework for Go with code generation
- **[Google Wire](https://github.com/google/wire)**: Dependency injection code generator
- **PostgreSQL**: Primary database with Atlas for migrations
- **Docker**: Containerization for development and deployment

## Quick Start

1.  Clone the repository

    ```bash
    git clone https://github.com/ahbey611/kratos-fiber-layout.git
    ```

2.  Install [Ent](https://github.com/ent/ent)

    ```bash
    go install entgo.io/ent/cmd/ent@latest
    ```

3.  Generate Ent

    ```bash
    make ent-gen init=true
    ```

4.  Make wire code

    ```bash
    make wire-gen
    ```

5.  Run docker compose for development

    ```bash
    make docker-dev-up
    ```

6.  Setup Postgresql schema

    You can setup the schema with postgres console or Atlas.

    6.1 Setup with postgres console.

    You can use any postgres client to connect to the database. Then run the following sql. This file can be found in the `scripts/create_greeting_table.sql` directory.
    You can also use the following command to create the table:

    ```sql
    -- Create "greetings" table
    CREATE TABLE public.greetings (
        "id" uuid NOT NULL DEFAULT gen_random_uuid(),
        "message" character varying NOT NULL,
        "created_at" timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
        "updated_at" timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
        PRIMARY KEY ("id")
    );
    ```

    6.2 Setup with Atlas

    1. Make sure you have installed [Atlas](https://atlasgo.io/getting-started#installation).

    2. Run the following command to generate the migration diff:

       ```bash
       make migrate-diff name=create_greeting_table
       ```

    3. Copy the follwing sql to `internal/domain/entity/ent/migrate/migrations/2025XXXXXXXXX_create_greeting_table.sql`, the `2025XXXXXXXXX` is the timestamp of the migration:

       ```sql
       -- Create "greetings" table
       CREATE TABLE "greetings" (
           "id" uuid NOT NULL DEFAULT gen_random_uuid(),
           "message" character varying NOT NULL,
           "created_at" timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
           "updated_at" timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
           PRIMARY KEY ("id")
       );
       ```

    4. Run the following command to apply the migration hash:

       ```bash
       make migrate-hash
       ```

    5. Run the following command to apply the migration:

       ```bash
       make migrate-apply url="postgres://postgres:123456@localhost:5432/kratos_fiber_layout?sslmode=disable&search_path=public"
       ```

       You will see the following output:

       ```bash
       Migrating to version 2025XXXXXXXXX (1 migrations in total):
       -- migrating version 2025XXXXXXXXX
           -> CREATE TABLE "greetings" (
                   "id" uuid NOT NULL DEFAULT gen_random_uuid(),
                   "message" character varying NOT NULL,
                   "created_at" timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
                   "updated_at" timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
                   PRIMARY KEY ("id")
               );
           -- ok (4.010833ms)

           ***

           -- 29.314458ms
           -- 1 migration
           -- 1 sql statement

       ```

    6. (Optional) Run the following command to check the migration status:

       ```bash
       make migrate-status url="postgres://postgres:123456@localhost:5432/kratos_fiber_layout?sslmode=disable&search_path=public"
       ```

       You will see the following output:

       ```bash
           Migration Status: OK
           -- Current Version: 20250810145306
           -- Next Version:    Already at latest version
           -- Executed Files:  1
           -- Pending Files:   0
       ```

    7. Run the project

       ```bash
       make run
       ```

       you will see the following output:

       ```bash
       ┌───────────────────────────────────────────────────┐
       │                   Fiber v2.52.9                   │
       │               http://127.0.0.1:8888               │
       │                                                   │
       │ Handlers ............. 9  Processes ........... 1 │
       │ Prefork ....... Disabled  PID ............. 90120 │
       └───────────────────────────────────────────────────┘
       ```

    8. Test the APIs

       You can use any API testing tool to test the APIs.

       Create a greeting

       ```bash
       curl -X POST http://localhost:8888/api/v1/greeting -H "Content-Type: application/json" -H "Authorization: Bearer 123456" -d '{"message": "Hello, World???"}'
       ```

       You will see the following output:

       ```json
       {
         "message": "Create greeting successfully",
         "code": "CREATE_GREETING_SUCCESS",
         "success": true,
         "status": 200,
         "data": {
           "id": "75097da9-0519-41f1-bb1d-607e5cb3618a",
           "message": "Hello, World???",
           "created_at": "2025-08-24T06:05:53Z",
           "updated_at": "2025-08-24T06:05:53Z"
         },
         "request_id": "76e0ffcf-af4b-4b3e-a885-bd7bc7255bf0",
         "timestamp": "2025-08-24T14:05:53Z"
       }
       ```

       Get all greetings

       ```bash
       curl -X GET http://localhost:8888/api/v1/greeting -H "Authorization: Bearer 123456"
       ```

       You will see the following output:

       ```json
       {
         "message": "Get all greetings successfully",
         "code": "GET_ALL_GREETINGS_SUCCESS",
         "success": true,
         "status": 200,
         "data": [
           {
             "id": "75097da9-0519-41f1-bb1d-607e5cb3618a",
             "message": "Hello, World???",
             "created_at": "2025-08-24T06:05:53Z",
             "updated_at": "2025-08-24T06:05:53Z"
           }
         ],
         "request_id": "78e0ffcf-af4b-4b3e-a885-bd7bc7255bf0",
         "timestamp": "2025-08-24T14:09:36Z"
       }
       ```

       Get a greeting by id

       ```bash
       curl -X GET http://localhost:8888/api/v1/greeting/75097da9-0519-41f1-bb1d-607e5cb3618a -H "Authorization: Bearer 123456"
       ```

       You will see the following output:

       ```json
       {
         "message": "Get greeting successfully",
         "code": "GET_GREETING_SUCCESS",
         "success": true,
         "status": 200,
         "data": {
           "id": "75097da9-0519-41f1-bb1d-607e5cb3618a",
           "message": "Hello, World???",
           "created_at": "2025-08-24T06:05:53Z",
           "updated_at": "2025-08-24T06:05:53Z"
         },
         "request_id": "77e0ffcf-af4b-4b3e-a885-bd7bc7255bf0",
         "timestamp": "2025-08-24T14:07:17Z"
       }
       ```

       Update a greeting

       ```bash
       curl -X PUT http://localhost:8888/api/v1/greeting/75097da9-0519-41f1-bb1d-607e5cb3618a -H "Content-Type: application/json" -H "Authorization: Bearer 123456" -d '{"message": "Hello, World!!!"}'
       ```

       You will see the following output:

       ```json
       {
         "message": "Update greeting successfully",
         "code": "UPDATE_GREETING_SUCCESS",
         "success": true,
         "status": 200,
         "data": {
           "id": "75097da9-0519-41f1-bb1d-607e5cb3618a",
           "message": "Hello, World!!!",
           "created_at": "2025-08-24T06:05:53Z",
           "updated_at": "2025-08-24T06:13:41Z"
         },
         "request_id": "7ae0ffcf-af4b-4b3e-a885-bd7bc7255bf0",
         "timestamp": "2025-08-24T14:13:41Z"
       }
       ```

       Delete a greeting

       ```bash
       curl -X DELETE http://localhost:8888/api/v1/greeting/75097da9-0519-41f1-bb1d-607e5cb3618a -H "Authorization: Bearer 123456"
       ```

       You will see the following output:

       ```json
       {
         "message": "Delete greeting successfully",
         "code": "DELETE_GREETING_SUCCESS",
         "success": true,
         "status": 200,
         "data": null,
         "request_id": "7ce0ffcf-af4b-4b3e-a885-bd7bc7255bf0",
         "timestamp": "2025-08-24T14:18:39Z"
       }
       ```

## License

MIT

## Contributing

If you find this project useful, please give me a star.
