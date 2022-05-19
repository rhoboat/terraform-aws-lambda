<!-- Frontmatter
type: service
name: Lambda Function HTTP API Gateway
description: Deploy an HTTP API Gateway integrated with Lambda functions.
category: networking
cloud: aws
tags: ["lambda"]
license: gruntwork
built-with: terraform
-->

# Lambda Function HTTP API Gateway

![Maintained by Gruntwork](https://img.shields.io/badge/maintained%20by-gruntwork.io-%235849a6.svg)
![Terraform version](https://img.shields.io/badge/tf-%3E%3D1.1.0-blue.svg)


## Overview

This module contains [Terraform](https://www.terraform.io) code to deploy [a HTTP (V2) API
Gateway](https://docs.aws.amazon.com/apigateway/latest/developerguide/http-api.html) to front Lambda functions so that
they can be invoked on HTTP calls.

![Serverless architecture](/_docs/serverless-v2-architecture.png?raw=true)

> **NOTE**
>
> If you are looking for a simple proxy to route all requests to a Lambda function, refer to the
> [api-gateway-proxy](../api-gateway-proxy) module.


## Features

- Expose serverless applications using API Gateway.
- Route different HTTP methods and paths to different Lambda functions.


## Learn

> **NOTE**
>
> This repo is a part of the [the Gruntwork Infrastructure as Code Library](https://gruntwork.io/infrastructure-as-code-library/),
> a collection of reusable, battle-tested, production ready infrastructure code.
> If you’ve never used the Gruntwork Modules before, make sure to read
> [Using Gruntwork Terraform Modules](https://docs.gruntwork.io/guides/working-with-code/using-modules)!

- [What is Amazon API Gateway?](https://docs.aws.amazon.com/apigateway/latest/developerguide/welcome.html)
- [What is the difference between HTTP API Gateway and REST API
  Gateway?](https://docs.aws.amazon.com/apigateway/latest/developerguide/http-api-vs-rest.html)


## Deploy

### Non-production deployment (quick start for learning)

If you just want to try this repo out for experimenting and learning, check out the following resources:

- [examples/lambda-http-api-gateway](/examples/lambda-http-api-gateway): This example contains sample code that uses
  this module to route two different requests to two different Lambda functions.


## Manage

### What is the syntax for the keys of the route_config input variable?

The `route_config` variable expects the keys to be HTTP API Gateway routes. Refer to the [official AWS
documentation](https://docs.aws.amazon.com/apigateway/latest/developerguide/http-api-develop-routes.html) for more
information on route syntax that API Gateway expects.


## Support

If you need help with this repo, [post a question in our knowledge base](https://github.com/gruntwork-io/knowledge-base/discussions?discussions_q=label%3Ar%3Aterraform-aws-service-catalog)
or [reach out via our support channels](https://docs.gruntwork.io/support) included with your subscription. If you’re
not yet a Gruntwork subscriber, [subscribe now](https://www.gruntwork.io/pricing/).

## Contributions

Contributions to this repo are both welcome and appreciated! If you fix a bug, add a new feature, or even wish to
contribute an entirely new module, we’re happy to accept pull requests, provide feedback, and run your changes
through our automated test suite.
See our [contribution guide](https://docs.gruntwork.io/guides/working-with-code/contributing) for instructions.

## License

Please see [LICENSE.txt](/LICENSE.txt) for details on how the code in this repo is licensed.
