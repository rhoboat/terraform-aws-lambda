import json
import os

def handler(event, context):
    body = {"message": os.environ["TEXT"]}
    return {"statusCode": 200, "body": json.dumps(body)}
