
cd /worker
minikube image build -t workertest:latest ./worker

cd ..

kubectl apply -f manifest.yaml

