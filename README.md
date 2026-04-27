Markdown

# Go Web App with Docker, Kubernetes & Helm

A Go web application containerized with Docker, deployed on Kubernetes (Minikube) using Helm. This project demonstrates a complete DevOps workflow for a simple web server serving static files.

## 🚀 Features

- Multi-stage Docker build (minimal final image ~16MB)
- Kubernetes Deployment (2 replicas for high availability)
- NodePort Service for local access
- Helm Chart for easy deployment & management
- Static HTML file serving

## 📋 Prerequisites

- [Docker](https://docs.docker.com/get-docker/)
- [Minikube](https://minikube.sigs.k8s.io/docs/start/)
- [kubectl](https://kubernetes.io/docs/tasks/tools/)
- [Helm](https://helm.sh/docs/intro/install/)

## 🏗️ Project Structure
.
├── Dockerfile # Multi-stage Docker build
├── main.go # Go web server
├── static/
│ └── index.html # Static HTML page
├── details/
│ └── details.go # Go module (details)
├── go.mod # Go module definition
├── go.sum # Go dependencies checksum
├── docker-compose.yml # Docker Compose (for local testing)
└── go-app-chart/ # Helm Chart
├── Chart.yaml # Chart metadata
├── values.yaml # Configurable values
└── templates/ # Kubernetes templates
├── deployment.yaml
└── service.yaml

text


## 🏃‍♂️ Quick Start

### 1. Build Docker Image
```bash
docker build -t go-app-ms:latest .
2. Load Image into Minikube
Bash

minikube image load go-app-ms:latest
3. Deploy with Helm
Bash

helm install my-go-app ./go-app-chart
4. Access the App
Bash

minikube service my-go-app-go-app-chart
Visit http://192.168.49.2:32033 (your port may vary)

🎮 Useful Commands
View Status
Bash

# List Helm releases
helm list

# Check pods and services
kubectl get pods,svc

# See detailed pod info
kubectl get pods -o wide
Update App
Bash

# Change values.yaml, then
helm upgrade my-go-app ./go-app-chart
Rollback
Bash

helm rollback my-go-app 1
Delete App
Bash

helm uninstall my-go-app
🛠️ Configuration
Edit go-app-chart/values.yaml to customize:

Parameter	Default	Description
replicaCount	2	Number of pod replicas
image.repository	go-app-ms	Docker image name
image.tag	latest	Image tag
image.pullPolicy	Never	Image pull policy
service.type	NodePort	Service type (NodePort/ClusterIP)
service.port	80	Service port
🗺️ Local Development
Without Kubernetes (Docker Compose)
Bash

docker-compose up --build
With Minikube (Hot Reload)
Bash

# After code changes, rebuild and load
docker build -t go-app-ms:latest .
minikube image load go-app-ms:latest
kubectl rollout restart deployment my-go-app-go-app-chart
🧪 Verify It Works
Bash

# Check pods are running
kubectl get pods
# Expected output: 2 pods with status "Running"

# Test the endpoint
curl http://192.168.49.2:$(kubectl get svc my-go-app-go-app-chart -o jsonpath='{.spec.ports[0].nodePort}')
📦 Tech Stack
Language: Go 1.23
Containerization: Docker (multi-stage build)
Orchestration: Kubernetes (Minikube)
Package Management: Helm v3
Base Image: alpine:latest
📝 License
MIT

🤝 Contributing
Fork the repository
Create your feature branch (git checkout -b feature/amazing-feature)
Commit your changes (git commit -m 'Add amazing feature')
Push to the branch (git push origin feature/amazing-feature)
Open a Pull Request
�� Author
Bopes

⭐ Star this repo if you found it helpful!

text


---

### How to use:
1. Create the file:
```bash
nano README.md
Paste the content above

Save and exit: Ctrl + X → Y → Enter

Add and commit:

Bash

git add README.md
git commit -m "docs: add comprehensive README with setup instructions"
git push
Or download it directly:
Bash

curl -o README.md https://raw.githubusercontent.com/your-username/your-repo/main/README.md
