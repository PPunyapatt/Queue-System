## Testing Exam (Queue System with Vue.js, Golang and Redis)
This repository is a test for an interview. It is a website for a queue system that starts from "A0" to "Z9". When the queue is reset, it returns to "00".

This project is built using **Vue.js** for the frontend, **Golang** for the backend, and **Redis** to store the current index and prevent race conditions.

## Running with docker
To run the application with docker, we need the following commands:
```
docker compose up -d
```
