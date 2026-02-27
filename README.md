# Learn K8s with Helm and Skaffold
A simple Go application to learn Kubernetes with Helm and Skaffold.

## Prerequisites
- OrbStack (or any other Kubernetes cluster)
- Kubernetes
- Helm
- Skaffold

## Setup Cluster
Make sure you have a Kubernetes cluster running. You can use OrbStack, Minikube, Docker Desktop, or any other Kubernetes cluster.

```bash
kubectl get nodes
```

## Run at Development
Use skaffold to run the application in development mode.

```bash
skaffold dev
```

Skaffold will automatically rebuild and redeploy the application when changes are detected.

## Access the Application (OrbStack)
You can see the application URL from OrbStack dashboard. The URL will be something like `http://learn-k8s-service.default.svc.cluster.local`