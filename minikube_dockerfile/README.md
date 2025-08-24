```bash
docker build -t python_simple_server .
minikube image load python_simple_server
kubectl apply -f app.yaml
curl $(minikube service pythonserver-service --url)
```
