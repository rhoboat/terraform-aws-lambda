import json
import os


def handler(event, context):
    body = {
        "secret_token": os.environ["SECRET_TOKEN"],
        "first": os.environ["FIRST"],
        "second": os.environ["SECOND"],
        "override": os.environ["OVERRIDE"],
    }

    return {"statusCode": 200, "body": json.dumps(body)}
