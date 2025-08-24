```bash
helm install myrelease ./mychart
kubectl get pod

# nginx のデフォルトページが表示される
kubectl run curl --rm --tty -i --restart='Never' --image curlimages/curl --command -- curl http://myrelease-mychart.default.svc.cluster.local

# apache に変更する
helm upgrade myrelease ./mychart -f custom-value.yaml

# apache のデフォルトページが表示される
kubectl run curl --rm --tty -i --restart='Never' --image curlimages/curl --command -- curl http://myrelease-mychart.default.svc.cluster.local
```
