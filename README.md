# Todo API Server with MongoDB

A RESTful API server for managing todos with user authentication, built with Go and MongoDB.

## Features

- User authentication with JWT
- Todo CRUD operations
- User management
- Device tracking
- Session management
- MongoDB for data persistence
- Redis for token management

## API Documentation

### Authentication Endpoints

#### Register User
```http
POST /api/auth/register
```
**Request Body:**
```json
{
  "email": "string",
  "password": "string",
  "name": "string"
}
```
**Response:** User details with status message

#### Login
```http
POST /api/auth/login
```
**Request Body:**
```json
{
  "email": "string",
  "password": "string"
}
```
**Response:** Access token and refresh token

#### Logout
```http
POST /api/auth/logout
```
**Headers:** Bearer token required
**Response:** Success message

#### Refresh Token
```http
POST /api/auth/refresh-token
```
**Headers:** Bearer token required
**Response:** New access token

### User Endpoints

#### Get Current User
```http
GET /api/users/me
```
**Headers:** Bearer token required
**Response:** Current user details

#### Change Name
```http
PATCH /api/users/me/change-name
```
**Headers:** Bearer token required
**Request Body:**
```json
{
  "name": "string"
}
```
**Response:** Updated user details

#### Change Password
```http
PATCH /api/users/me/change-password
```
**Headers:** Bearer token required
**Request Body:**
```json
{
  "oldPassword": "string",
  "newPassword": "string"
}
```
**Response:** Success message

#### Get User Sessions
```http
GET /api/users/sessions
```
**Headers:** Bearer token required
**Response:** List of active sessions

### Todo Endpoints

#### Create Todo
```http
POST /api/todos
```
**Headers:** Bearer token required
**Request Body:**
```json
{
  "title": "string",
  "description": "string",
  "priority": "string",
  "dueDate": "string",
  "tags": ["string"]
}
```
**Response:** Created todo details

#### Get All Todos
```http
GET /api/todos
```
**Headers:** Bearer token required
**Query Parameters:**
- `page` (default: 1)
- `limit` (default: 10, max: 100)
- `completed` (boolean)
- `priority` (string)
- `tag` (string)
- `q` (search query)
- `sort_by` (string)
- `sort_order` (asc/desc)

**Response:** List of todos with pagination

#### Get Todo by ID
```http
GET /api/todos/{id}
```
**Headers:** Bearer token required
**Response:** Todo details

#### Update Todo
```http
PUT /api/todos/{id}
```
**Headers:** Bearer token required
**Request Body:**
```json
{
  "title": "string",
  "description": "string",
  "priority": "string",
  "dueDate": "string",
  "tags": ["string"]
}
```
**Response:** Updated todo details

#### Delete Todo
```http
DELETE /api/todos/{id}
```
**Headers:** Bearer token required
**Response:** Success message

#### Mark Todo as Completed
```http
PATCH /api/todos/{id}/complete
```
**Headers:** Bearer token required
**Response:** Updated todo details

#### Mark Todo as Incomplete
```http
PATCH /api/todos/{id}/incomplete
```
**Headers:** Bearer token required
**Response:** Updated todo details

### Admin Endpoints

#### Get User by ID
```http
GET /api/users/{id}
```
**Headers:** Bearer token required (admin)
**Response:** User details

#### Activate User
```http
PATCH /api/users/{id}/activate
```
**Headers:** Bearer token required (admin)
**Response:** Success message

#### Deactivate User
```http
PATCH /api/users/{id}/deactivate
```
**Headers:** Bearer token required (admin)
**Response:** Success message

#### Delete User
```http
DELETE /api/users/{id}
```
**Headers:** Bearer token required (admin)
**Response:** Success message

## Authentication

The API uses JWT (JSON Web Token) for authentication. To access protected endpoints:

1. Obtain a token by logging in
2. Include the token in the Authorization header:
```
Authorization: Bearer <your_token>
```

## Response Format

All API responses follow this format:

```json
{
  "data": {},        // Response data (if any)
  "message": "",     // Response message
  "error": {         // Error information (if any)
    "code": "",      // Error code
    "message": ""    // Error message
  }
}
```

## Error Codes

Common error codes you might encounter:

- `INVALID_JSON`: Invalid request body format
- `UNAUTHORIZED`: Missing or invalid authentication
- `BAD_REQUEST`: Invalid request parameters
- `NOT_FOUND`: Resource not found
- `INTERNAL_SERVER_ERROR`: Server error

## Running the Server

1. Make sure MongoDB and Redis are running
2. Configure environment variables
3. Run the server:
```bash
go run cmd/todo/main.go
```

## Docker Support

The project includes Docker support. To run using Docker:

```bash
docker-compose up -d
```

This will start the API server along with MongoDB and Redis instances.
