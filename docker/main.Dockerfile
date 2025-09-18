ARG AWS_ACCOUNT_ID
ARG AWS_REGION
ARG GOLANG_SCRATCH_IMAGE_TAG

FROM ${AWS_ACCOUNT_ID}.dkr.ecr.${AWS_REGION}.amazonaws.com/golang-scratch:${GOLANG_SCRATCH_IMAGE_TAG}
COPY main /
# COPY schema-update / # uncomment that part while modifying that file
ENTRYPOINT ["/main"]
