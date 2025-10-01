
# Portfolio API

This is a simple Go-based portfolio backend API using Gin and PostgreSQL (Neon). It allows users to submit inquiries and fetch all inquiries.

---

## **Run the Project Locally**

1. Make sure you have a `.env` file with the following variables:

```env
DATABASE_URL=your_postgres_connection_string
PORT=5100
FRONTEND_URL=http://localhost:3000
```

2. Run the Go server:

```bash
go run .
```

The server will start on the port specified in `.env` (default `5100`).

---

## **Run the Project with Docker**

1. Build the Docker image:

```bash
docker build -t portfolio-api .
```

2. Run the container:

```bash
docker run -p 5100:5100 portfolio-api
```

- The server automatically reads the `.env` file included in the project.  
- API endpoints remain the same:
  - `POST /submit` → Submit inquiries  
  - `GET /inquiries` → Fetch inquiries  

3. Optional: Check container logs:

```bash
docker logs -f <container_id>
```

---

## **API Endpoints**

### 1. **Submit an Inquiry**

**Endpoint:** `POST /submit`  
**Content-Type:** `application/json`

**cURL Example:**

```bash
curl --location 'http://localhost:5100/submit' --header 'Content-Type: application/json' --data-raw '{
    "name": "dinesh chowdary",
    "email": "dinu@gmail.com",
    "message": "Hello, shall we connect regarding job!"
}'
```

**Response:**

```json
{
    "status": "success",
    "message": "Thank you, dinesh chowdary! Your message has been sent successfully. We will get back to you soon."
}
```

---

### 2. **Get All Inquiries**

**Endpoint:** `GET /inquiries`

**cURL Example:**

```bash
curl --location 'http://localhost:5100/inquiries'
```

**Response:**

```json
{
    "status": "success",
    "message": "Inquiries fetched successfully",
    "data": [
        {
            "id": 2,
            "name": "dinesh chowdary",
            "email": "dinu@gmail.com",
            "message": "Hello, shall we connect regarding job!",
            "created_at": "2025-09-26T06:46:49.645968Z"
        },
        {
            "id": 1,
            "name": "John Doe",
            "email": "john@example.com",
            "message": "Hello, this is a test message!",
            "created_at": "2025-09-26T06:37:10.818354Z"
        }
    ],
    "meta": {
        "count": 2
    }
}
```

---

## **Notes**

- Make sure PostgreSQL/Neon is running and your connection string is correct.  
- Docker image includes the Go server binary and reads the `.env` file automatically.  
- Use `go run .` for local testing or Docker for containerized deployment.  
- The responses are standardized with `status`, `message`, and `data` fields for consistency.
