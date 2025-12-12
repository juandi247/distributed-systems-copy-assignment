# Worker
You can use this directory to code your worker.
Please keep the following files:
- `Dockerfile`: Used by the grading system to build the worker image
- `workerimage.txt`: Please put the name of the resulting image here just as it is referred in your kubernetes manifest(s) here. For example, if your worker specification contains `image: janedoe/compressionworker:v1`, put `janedoe/compressionworker:v1` in this file. The grading system will replace it with the place where it puts its images.
- `odyssey.txt`: This is the file you will compress. Include it in your image using the Dockerfile
