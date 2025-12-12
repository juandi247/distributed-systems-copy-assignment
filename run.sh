#!/bin/bash
namespace="u$(cat matnr.txt)"
# Since Zookeper takes time to start up, we start it beforehand and wait a moment
kubectl apply -n $namespace -f zookeper_manifest.yaml
sleep 20
#Deploy the manifest (The imgage locations are replaced beforehand)
kubectl apply -f manifest.yaml
#Check if the api service is going up (You need to install jq to test this!)
tries=0
kube_command="kubectl get -n $namespace services | jq ' .items | length'"
while [ $(kube_command) -eq 0 ] ; do
  sleep 20
  $tries++
  if [ $tries -gt 5 ] ; then break; fi
done
# give the workers and the service some time
sleep 20
# set up a connection to the service using port-forwarding (Yes, you need to name your service accoringly and use the right port)
kubectl port-forward -n $namespace service/apiservice 8080 &
pid=$!
# fetch the compressed file
curl --silent --show-error  http://localhost:8080 --output compressed 
#tear down the deployment
kill -term $pid
wait $pid
kubectl delete -f manifest.yaml
kubectl delete -n $namespace -f zookeper_manifest.yaml
#inflate the compressed file (using the inflation program you have to write)
./inflate compressed inflated
# compare the results
[ $(sha256sum inflated | awk ' { print $1 }' ) = $(sha256sum worker/odyssey.txt | awk ' { print $1 }' ) ]
