```bash
minikube start
minikube addons enable ingress
kubectl apply -f ingress.yaml
echo $(minikube ip) web.local | sudo tee -a /etc/hosts
curl http://web.local
```
