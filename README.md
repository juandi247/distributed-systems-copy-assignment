# Assignment 1: ZooKeeper in Kubernetes

## What awaits you
You'll develop a small distributed application that uses ZooKeeper to hold the running instances together. The final task will be published later, but if you want, you can already familiarize yourself with ZooKeeper:
- There are some e-books freely available at the SLUB: https://katalog.slub-dresden.de/id/0-1680316427 and https://katalog.slub-dresden.de/id/0-1680272268 for example
- There are two documentation sources: https://cwiki.apache.org/confluence/display/ZOOKEEPER/Index and https://zookeeper.apache.org/doc/current/index.html

## The final task
Write a program for a set of workers that compress the file `worker/odyssey.txt` using Huffmann Encoding and a program that inflates it back.
For compression, use ZooKeeper to coordinate your set of workers. The number of workers may vary between 2 and 4.
Each worker should count symbols for a part of the input file and later compress this part. Which worker does which part will be decided dynamically after the workers start up.
The workers need to combine their counting results and need to wait until they are all done with counting.
To collect the results, build a small API service: The workers send their results to this API service and the outside can get the combined result from it.
The inflation program will not be a distributed one.

Please run your workers and the API service in a separate namespace, whose name is `u`, followed by your student ID/immatriculation number. The grader relies on that.

## What the automated grader will do:
1. Set the number of workers by replacing the values in the `worker/Dockerfile` and `manifest.yaml` respectively.
2. Build the worker image and the api service image using the `Dockerfile`s and push the results to its own registry
3. Replace the image addresses in the `manifest.yaml` with the ones of the grader's registry using `worker/workerimage.txt` and `apiservice/apiimage.txt` to find their initial vaules
4. Run `run.sh`

So, by building the images, getting them into kubernetes by a method of your choice and running `run.sh`, you should get the same results the grader will get

## Deadline: January 17, 23:59:59 CET

*Remark for Windows users: I will upload a PowerShell equivalent of run.sh until the end of Dec. 2th. You can still start to work on the assigment. Parsing kubectl results in Windows turned out to be slightly more difficult.*

## The initial task

Until the week after next week (29th Nov.), I want you to have a ZooKeeper instance running in a Kubernetes cluster. You can create the cluster however you like, but I strongly recommend using Minikube (https://minikube.sigs.k8s.io/docs/). I also suggest using one of the already existing manifests (https://github.com/kubernetes-zookeeper/kubernetes-zookeeper/blob/master/manifests) to roll out ZooKeeper. Choose the manifest wisely. **This manifest might contain a small error, which you should be able to fix yourself by looking up the documentation for StatefulSets**

So, until then:
- Fork this repository
- Set up a cluster
- Install the Kubernetes Dashboard (in minikube, there is an addon for this)
- Create a namespace, whose name is `u`, followed by your student ID/immatriculation number
- Deploy ZooKeeper on the cluster in the namespace you just created

In order to document your work, put the following files in your forked repository, inside the `outputs` directory
- A file containing a list of all the pods in your cluster, created with kubectl
- A file containing a list of all the services in your cluster, created with kubectl
- A file containing all the details about your ZooKeeper `Pod`, created with kubectl
