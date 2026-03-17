# Bleed Microservices

60% code coverage is required for all services.

## Overview


### Architecture
---
The project follows the principles of Clean Architecture, which emphasizes separation of concerns and independence of frameworks. The architecture is divided into four main layers:

![Clean Architecture](docs/images/architecture.png "Clean Architecture")

### CQRS Implementation
---
The project implements the CQRS pattern, which separates the read and write operations of the application. The write operations are handled by the command side, while the read operations are handled by the query side. This separation allows for better scalability and performance.

![CQRS Implementation with Kafka](docs/images/cqrs.png "Command Query Relationship Segregation Implementation with Kafka")

## Getting Started

### Requirements
---
- Go 1.16
- Docker
- Docker Compose
- Make
- bc

### Setting up Local Kubernetes Cluster with minikube
---

Install minikube with the following command on linux.

```bash
$ curl -LO https://github.com/kubernetes/minikube/releases/latest/download/minikube-linux-amd64

$ sudo install minikube-linux-amd64 /usr/local/bin/minikube && rm minikube-linux-amd64
```
Start the kubernetes cluster with some juice for the VM.

```bash
$ minikube start --cpus 2 --memory 11900 --disk-size 100g
```

Create A New Namespace for the project.
We are going to create a namespace called `bleed_local` for the project's local development environment incside kubernetes.

```bash
$ kubectl create namespace bleed_local
```

### Installing Helm Package Manager for Kubernetes
---

Install Helm with the following command on linux.

```bash
$ curl https://baltocdn.com/helm/signing.asc | gpg --dearmor | sudo tee /usr/share/keyrings/helm.gpg > /dev/null

$ sudo apt-get install apt-transport-https --yes

$ echo "deb [arch=$(dpkg --print-architecture) signed-by=/usr/share/keyrings/helm.gpg] https://baltocdn.com/helm/stable/debian/ all main" | sudo tee /etc/apt/sources.list.d/helm-stable-debian.list

$ sudo apt-get update

$ sudo apt-get install helm
```
