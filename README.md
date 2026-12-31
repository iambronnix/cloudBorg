# CloudBorg: Distributed Task Orchestrator (Prototype)

> **Status:** 🚧 Early-Stage Architectural Prototype. 
> The core interfaces, data structures, and concurrency models are in place. The networking and Docker execution layers are currently in development.

CloudBorg is a lightweight distributed task scheduling engine written in Go, inspired by Google's Borg and Kubernetes. This project is my deep dive into distributed systems architecture, focusing on how to safely manage state across multiple nodes.

## 🧠 System Architecture

The project is designed with a modular architecture to separate concerns:

*   **`manager`**: The master node. Holds the global state, manages the task queue, and handles scheduling logic.
*   **`worker`**: The agent that executes tasks. (Currently simulates task execution; Docker integration is on the roadmap).
*   **`scheduler`**: An extensible interface. The current implementation uses a simple `RoundRobin` strategy, but the interface allows for plug-and-play algorithms (e.g., Resource-Aware scheduling).
*   **`task` & `node`**: The core domain models representing workloads and compute resources.
