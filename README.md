# Go RabbitMQ Learning

This project is a dedicated learning environment for implementing a **Message Broker** system using **RabbitMQ** and **Golang**.

## How To Run
1. Copy file `.env.example` to `.env`
  ```sh
  cp env.example .env
  ```

2. Spin Up the Project Use Docker Compose to build and run all services:
  ```sh
  docker compose up -d --build
  ```

3. Monitoring & Testing
  * Management UI: http://localhost:15672 (User/Pass: guest)
  * Producer API: http://localhost:3000/send-email

## ⚙️ How It Works
1. **Publish**: The **Producer (API)* sends JSON messages to the email_exchange using a specific routing_key.

2. **Smart Routing**: Messages enter the email_queue, which is pre-configured with **Dead Letter Exchange (DLX)** settings.

3. **Worker Pool**: The **Consumer** limits concurrent processing using a **Semaphore pattern** (Go Channels) based on the Workers count in the .env file.

4. **Ack/Nack Mechanism**:
* **Success**: Message is **Acked** and permanently removed from the queue.
* **Failure**: Message is **Nacked** (requeue=false), automatically moving it to the email_dlq **(Dead Letter Queue)** via the DLX for investigation.