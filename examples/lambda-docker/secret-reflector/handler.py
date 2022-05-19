import json
import os

def handler(event, context):
    body = {
        "secret_token": os.environ["SECRET_TOKEN"],
    }

    return {"statusCode": 200, "body": json.dumps(body)}
