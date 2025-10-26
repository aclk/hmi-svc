# VLM HMI API Documentation

## Overview

This document describes the API endpoints available in the VLM HMI system for frontend-backend integration.

## Base URL

- Development: `http://localhost:8080`
- Production: Configure via environment variables

## Authentication

Most endpoints require JWT authentication. Include the token in the Authorization header:

```
Authorization: Bearer <your-jwt-token>
```

## API Endpoints

### Authentication Endpoints

#### Login
- **POST** `/gw/screenDev/v1/sys/tologining`
- **Description**: Authenticate user and get JWT token
- **Body**:
  ```json
  {
    "username": "admin",
    "password": "admin123"
  }
  ```
- **Response**:
  ```json
  {
    "success": true,
    "result": {
      "token": "jwt-token-here",
      "user": {
        "username": "admin",
        "role": "administrator"
      }
    }
  }
  ```

#### Get Current User
- **GET** `/gw/screenDev/v1/sys/getCurrentUser`
- **Description**: Get current authenticated user information
- **Headers**: `Authorization: Bearer <token>`
- **Response**:
  ```json
  {
    "success": true,
    "result": {
      "username": "admin",
      "role": "administrator",
      "permissions": ["read", "write", "admin"]
    }
  }
  ```

#### Logout
- **POST** `/gw/screenDev/v1/sys/logout`
- **Description**: Logout current user
- **Headers**: `Authorization: Bearer <token>`
- **Response**:
  ```json
  {
    "success": true,
    "message": "Logged out successfully"
  }
  ```

### System Status Endpoints

#### Get System Status
- **GET** `/api/system/status`
- **Description**: Get overall system health status
- **Response**:
  ```json
  {
    "success": true,
    "result": {
      "status": "正常",
      "uptime": "24h 30m",
      "lastUpdate": "2024-01-01 12:00:00",
      "components": {
        "plc": "正常",
        "database": "正常",
        "websocket": "正常",
        "modbus": "正常"
      }
    }
  }
  ```

#### Get Alert Count
- **GET** `/api/alerts/count`
- **Description**: Get current alert count
- **Response**:
  ```json
  {
    "success": true,
    "result": {
      "count": 3,
      "critical": 1,
      "warning": 2,
      "info": 0
    }
  }
  ```

#### Get Recent Activities
- **GET** `/api/activities/recent`
- **Description**: Get recent system activities
- **Response**:
  ```json
  {
    "success": true,
    "result": [
      {
        "id": "1",
        "timestamp": "2024-01-01 12:00:00",
        "type": "operation",
        "message": "Tray T001 moved to position A1-01",
        "user": "admin"
      }
    ]
  }
  ```

### System Parameters

#### Get System Parameters
- **GET** `/api/system/parameters`
- **Description**: Get system configuration parameters
- **Response**:
  ```json
  {
    "success": true,
    "result": {
      "conveyor_speed": 2000,
      "lift_timeout": 30,
      "door_timeout": 10,
      "emergency_stop_enabled": true
    }
  }
  ```

#### Update System Parameters
- **POST** `/api/system/parameters`
- **Description**: Update system configuration parameters
- **Body**:
  ```json
  {
    "conveyor_speed": 2500,
    "lift_timeout": 35
  }
  ```
- **Response**:
  ```json
  {
    "success": true,
    "message": "Parameters updated successfully"
  }
  ```

### Tray Management

#### Get Tray List
- **GET** `/api/tray/list` (Public for testing)
- **GET** `/rest/v2/api/tray/list` (Protected)
- **Description**: Get list of all trays with their status
- **Response**:
  ```json
  {
    "success": true,
    "result": [
      {
        "id": "T001",
        "position": "A1-01",
        "status": "occupied",
        "weight": 45.2,
        "material": "Steel Parts",
        "lastUpdate": "2024-01-01 12:00:00"
      }
    ]
  }
  ```

### Machine Control

#### Get Machine Tags
- **GET** `/api/machine/tags` (Public for testing)
- **GET** `/gw/screenDev/v1/sys/machine/getTagsByPage` (Protected)
- **Description**: Get machine PLC tags and status
- **Response**:
  ```json
  {
    "success": true,
    "result": {
      "plc_connected": true,
      "modbus_status": "connected",
      "conveyor_speed": 2000,
      "lift_position": 150,
      "door_status": "closed",
      "emergency_stop": false,
      "operation_mode": "automatic"
    }
  }
  ```

#### Process Machine Operation
- **POST** `/gw/screenDev/v1/sys/machine/process`
- **Description**: Execute machine operation
- **Headers**: `Authorization: Bearer <token>`
- **Body**:
  ```json
  {
    "operation": "quick_pick",
    "parameters": {
      "tray_id": "T001",
      "position": "A1-01"
    }
  }
  ```
- **Response**:
  ```json
  {
    "success": true,
    "result": {
      "operation_id": "op_123",
      "status": "completed",
      "message": "Operation completed successfully"
    }
  }
  ```

## WebSocket Endpoints

### Connection
- **URL**: `ws://localhost:8080/ws`
- **Protocol**: STOMP over WebSocket
- **Description**: Real-time data updates

### Topics

#### System Status Updates
- **Topic**: `/topic/system/status`
- **Frequency**: Every 60 seconds
- **Message Format**:
  ```json
  {
    "status": "正常",
    "components": {
      "plc": "正常",
      "database": "正常",
      "websocket": "正常",
      "modbus": "正常"
    },
    "timestamp": "2024-01-01 12:00:00"
  }
  ```

#### Tray Status Updates
- **Topic**: `/topic/trays`
- **Frequency**: Every 30 seconds
- **Message Format**:
  ```json
  [
    {
      "id": "T001",
      "position": "A1-01",
      "status": "occupied",
      "weight": 45.2,
      "lastUpdate": "2024-01-01 12:00:00"
    }
  ]
  ```

#### Machine Status Updates
- **Topic**: `/topic/machine/status`
- **Frequency**: Every 15 seconds
- **Message Format**:
  ```json
  {
    "plc_connected": true,
    "modbus_status": "connected",
    "conveyor_speed": 2000,
    "lift_position": 150,
    "door_status": "closed",
    "emergency_stop": false,
    "operation_mode": "automatic",
    "last_heartbeat": "2024-01-01 12:00:00"
  }
  ```

#### Alert Updates
- **Topic**: `/topic/alerts`
- **Frequency**: Real-time
- **Message Format**:
  ```json
  {
    "count": 3,
    "alert": {
      "id": "alert_123",
      "severity": "warning",
      "message": "Conveyor speed below optimal",
      "timestamp": "2024-01-01 12:00:00"
    }
  }
  ```

#### Activity Updates
- **Topic**: `/topic/activities`
- **Frequency**: Real-time
- **Message Format**:
  ```json
  {
    "activity": {
      "id": "activity_123",
      "type": "operation",
      "message": "Tray T001 moved to position A1-01",
      "user": "admin",
      "timestamp": "2024-01-01 12:00:00"
    }
  }
  ```

## Error Handling

### HTTP Status Codes
- `200` - Success
- `400` - Bad Request
- `401` - Unauthorized
- `403` - Forbidden
- `404` - Not Found
- `422` - Validation Error
- `500` - Internal Server Error

### Error Response Format
```json
{
  "success": false,
  "error": {
    "code": "VALIDATION_ERROR",
    "message": "Invalid input parameters",
    "details": {
      "field": "username",
      "issue": "required"
    }
  }
}
```

## Rate Limiting

- API endpoints: 100 requests per minute per IP
- WebSocket connections: 10 connections per IP
- Authentication endpoints: 5 attempts per minute per IP

## Testing

Use the integration test suite to verify all endpoints:

```bash
npm run test:integration
```

This will test all endpoints and provide a comprehensive report of API health and functionality.
