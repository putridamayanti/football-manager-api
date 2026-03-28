# Football Team Manager API

A RESTful API built with Go, Gin, and GORM to manage football teams, players, users, and match events.

## Features

- **Authentication:** JWT-based user login.
- **User Management:** Full CRUD operations for application users.
- **Team Management:** Manage football teams and their respective players.
- **Match Management:** Manage matches, generate match reports, and track match events.

## Tech Stack

- **Language:** Go (1.25+)
- **Framework:** [Gin](https://gin-gonic.com/)
- **ORM:** [GORM](https://gorm.io/)
- **Database:** PostgreSQL
- **Security:** JWT (JSON Web Tokens) for authentication, bcrypt for passwords

## Architecture

The project follows a cleanly separated repository pattern:
- `cmd/api`: The application entry point
- `internal/configs`: Database and environment configuration
- `internal/handlers`: HTTP handlers/controllers processing requests and responses
- `internal/services`: Core business logic
- `internal/repositories`: Database interaction using GORM
- `internal/models`: Database entities and structs
- `internal/routes`: API route definitions

## Getting Started

### Installation

1. **Clone the repository** (if not already done)
   ```bash
   git clone <repository_url>
   cd football-team-manager-api
   ```

2. **Download dependencies**
   ```bash
   go mod tidy
   ```

3. **Configure Environment Variables**
   Make a copy of the example environment file:
   ```bash
   cp .env.example .env
   ```
   Update the `.env` file with your database connection details and JWT secret.

4. **Run the API**
   ```bash
   go run cmd/api/main.go
   ```
   The API will default to running on `http://localhost:8080` (or as configured).

## API Endpoints

### Authentication
- `POST /api/auth/login` - Authenticate user and get JWT

### Users (Protected)
- `GET /api/users` - Get all users
- `GET /api/users/:id` - Get user by ID
- `POST /api/users` - Create a new user
- `PUT /api/users/:id` - Update user details
- `DELETE /api/users/:id` - Delete user

### Teams (Protected)
- `GET /api/teams` - Get all teams
- `GET /api/teams/:id` - Get team by ID
- `POST /api/teams` - Create a new team
- `PUT /api/teams/:id` - Update a team
- `DELETE /api/teams/:id` - Delete a team

#### Team Players (Protected)
- `GET /api/teams/players` - Get all players
- `POST /api/teams/players` - Create a new player
- `GET /api/teams/players/:id` - Get player by ID
- `PUT /api/teams/players/:id` - Update a player
- `DELETE /api/teams/players/:id` - Delete a player

### Matches (Protected)
- `GET /api/matches` - Get all matches
- `GET /api/matches/:id` - Get match by ID
- `POST /api/matches` - Create a new match
- `PUT /api/matches/:id` - Update a match
- `DELETE /api/matches/:id` - Delete a match
- `GET /api/matches/report/:id` - Get detailed match report

#### Match Events (Protected)
- `GET /api/matches/events` - Get all match events
- `POST /api/matches/events` - Create a match event (e.g., Goal, Card)
- `GET /api/matches/events/:id` - Get an event by ID
- `PUT /api/matches/events/:id` - Update an event
- `DELETE /api/matches/events/:id` - Delete an event
