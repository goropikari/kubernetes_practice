```bash
minikube delete --all
minikube start
minikube addons enable metrics-server
kubectl apply -f hpa.yaml

# 負荷をかけて pod が増えるのを観察する
go run main.go "$(minikube service web-app-service --url)"

# pod の数を確認する. cpu の使用率が確認できるまで数分必要
watch kubectl get hpa
watch kubectl get pod
```
