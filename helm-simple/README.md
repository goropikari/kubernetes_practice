```bash
helm install myrelease ./mychart/

curl $(minikube service web-app-service --url)

helm upgrade myrelease ./mychart/ -f custom-value.yaml

curl $(minikube service web-app-service --url)
```
