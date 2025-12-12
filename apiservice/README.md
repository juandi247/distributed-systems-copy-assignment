# API service
You can use this directory to code your API service.
Please keep the following files:
- `Dockerfile`: Used by the grading system to build the API service image
- `apiimage.txt`: Please note the name of the resulting image here just as it is referred in your kubernetes manifest(s). For example, if your worker specification contains `image: janedoe/apiservice:v1`, put `janedoe/apiservice:v1` in this file. The grading system will replace it with the place where it puts its images.
