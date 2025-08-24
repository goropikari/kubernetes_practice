```bash
minikube start
minikube addons enable metrics-server
helmfile template # kubernetes マニフェストを確認

helmfile apply

curl $(minikube service web-app-service --url)

helmfile destroy
```
