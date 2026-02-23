# Gotask

Gotask is a simple Go-based web application for user authentication and profile management. It provides endpoints for user registration, login, and profile creation/retrieval, secured with JWT authentication. The application uses PostgreSQL as the database and is built with the Chi router for HTTP routing.

## Features

- User registration and login with password hashing (bcrypt)
- JWT-based authentication
- Profile creation and retrieval for authenticated users
- Input validation for DTOs
- Error logging and recovery middleware
- Database migrations with GORM

## Tech Stack

- **Language**: Go 1.25.6
- **Framework**: Chi v5 for routing
- **Database**: PostgreSQL with GORM
- **Authentication**: JWT (golang-jwt/jwt/v5)
- **Password Hashing**: bcrypt (golang.org/x/crypto)
- **Environment**: godotenv for loading .env files

## Installation

1. Clone the repository:
   ```bash
   git clone https://github.com/solanoize/gober.git
   cd gober
   ```
2. Create a `.env` file in the root directory:
    ```bash
    touch .env
    ```
    Add the following environment variables (see Environment Variables section for details):
    ```
    JWT_SECRET=your_super_secret_jwt_key
    DSN_POSTGRES=host=localhost user=postgres password=postgres dbname=gober port=5432 sslmode=disable TimeZone=Asia/Jakarta
    SERVER_PORT=:5000
    ```

2. Install dependencies:
   ```bash
   go mod tidy
   ```

3. Set up the environment variables by copying and editing the `.env` file:
   ```bash
   cp .env.example .env  # If .env.example exists, otherwise create .env
   ```
   Update the values in `.env` as needed (see Environment Variables section).

4. Ensure PostgreSQL is running and create the database specified in `DSN_POSTGRES`.

## Environment Variables

Create a `.env` file in the root directory with the following variables:

```
JWT_SECRET=your_super_secret_jwt_key
DSN_POSTGRES=host=localhost user=postgres password=postgres dbname=gober port=5432 sslmode=disable TimeZone=Asia/Jakarta
SERVER_PORT=:5000
```

- `JWT_SECRET`: Secret key for JWT token signing.
- `DSN_POSTGRES`: PostgreSQL connection string.
- `SERVER_PORT`: Port for the server to run on.

## Database Setup

The application uses GORM for database interactions. On startup, it automatically migrates the models (`User` and `Profile`).

Ensure your PostgreSQL database is set up and accessible via the `DSN_POSTGRES` environment variable.

## Running the Application

1. Start the server:
   ```bash
   go run main.go
   ```

2. The server will run on the port specified in `SERVER_PORT` (default: :5000).

## API Endpoints

### User Endpoints

- **POST /users/register**: Register a new user.
  - Body: JSON with `name`, `email`, `password`, `repeatPassword`.
  - Response: User details on success.

- **POST /users/login**: Login a user.
  - Body: JSON with `email`, `password`.
  - Response: JWT token on success.

- **GET /users/private**: Protected route (requires Bearer token).
  - Response: "Ini route protected!" message.

### Profile Endpoints

- **POST /profiles/**: Create a profile for the authenticated user.
  - Headers: `Authorization: Bearer <token>`
  - Body: JSON with `firstName`, `lastName`, `address`, `active`.
  - Response: Profile details on success.

- **GET /profiles/me**: Get the profile of the authenticated user.
  - Headers: `Authorization: Bearer <token>`
  - Response: Profile details.

## Project Structure

```
.
├── .env
├── .gitignore
├── go.mod
├── main.go
├── internal/
│   ├── config/
│   │   ├── app_config.go
│   │   ├── db_config.go
│   │   ├── log_config.go
│   │   └── server_config.go
│   ├── dto/
│   │   ├── profile_dto.go
│   │   └── user_dto.go
│   ├── entity/
│   │   ├── profile_entity.go
│   │   └── user_entity.go
│   ├── handler/
│   │   ├── profile_handler.go
│   │   └── user_handler.go
│   ├── helpers/
│   │   ├── auth_helper.go
│   │   └── logger.go
│   ├── mapper/
│   │   └── profile_mapper.go
│   ├── middleware/
│   │   ├── common_middleware.go
│   │   └── user_middleware.go
│   ├── repository/
│   │   ├── profile_repo.go
│   │   └── user_repo.go
│   ├── router/
│   │   ├── profile_router.go
│   │   └── user_router.go
│   ├── service/
│   │   ├── profile_service.go
│   │   └── user_service.go
│   └── validator/
│       ├── profile_validator.go
│       └── user_validator.go
```

## Contributing

1. Fork the repository.
2. Create a feature branch.
3. Make your changes and test them.
4. Submit a pull request.

## License

This project is licensed under the MIT License.