# This expects the GitHub Token to be passed in as a Buildkit secret. Refer to
# https://docs.docker.com/develop/develop-images/build_enhancements/#new-docker-build-secret-information for more
# information.
# Example command: docker build --secret id=github-token,env=GITHUB_OAUTH_TOKEN --tag gruntwork/lambdafn .
#
# Note that this Dockerfile uses multi-stage builds to separate the entrypoint binary building stage from the final
# lambda image. This avoids the need to setup a go build system in the Lambda python container.
#
# Create the run-lambda-entrypoint docker entrypoint utility
FROM golang:1.18-alpine AS entrypointbuild

ARG modules_tag=v0.19.0
ARG modules_branch

# If the secret is not defined, make it clear to the user.
RUN --mount=type=secret,id=github-token if [ -z "$(cat /run/secrets/github-token)" ]; then echo "ERROR: You must pass a GitHub PAT as a docker secret named github-token."; exit 1; fi

RUN apk add --no-cache jq bash sudo curl && echo "set disable_coredump false" > /etc/sudo.conf

RUN --mount=type=secret,id=github-token curl -Ls https://raw.githubusercontent.com/gruntwork-io/gruntwork-installer/master/bootstrap-gruntwork-installer.sh | bash /dev/stdin --version v0.0.37 \
    && GITHUB_OAUTH_TOKEN="$(cat /run/secrets/github-token)" gruntwork-install \
      --repo "https://github.com/gruntwork-io/terraform-aws-lambda" \
      --module-name "run-lambda-entrypoint" \
      --tag "$modules_tag" --branch "$modules_branch"


# Build Stage 2
# Bundle the artifact into a lambda function container
FROM public.ecr.aws/lambda/python:3.9

COPY --from=entrypointbuild /usr/local/bin/run-lambda-entrypoint /usr/local/bin/run-lambda-entrypoint

COPY handler.py ${LAMBDA_TASK_ROOT}

ENTRYPOINT ["/usr/local/bin/run-lambda-entrypoint", "--entrypoint", "/lambda-entrypoint.sh"]
CMD [ "handler.handler" ]
