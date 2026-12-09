import logging
import os
import time
import traceback
from pathlib import Path

import requests

ready = Path("/tmp/demo-apps-ready")
ready.unlink(missing_ok=True)
url = os.environ["TARGET_URL"]
ca = os.environ["TLS_CA"]

j = 0
while True:
    j += 1
    payload = (
        "------WebKitFormBoundary7MA4YWxkTrZu0gW\r\nContent-Disposition: form-data; name=\"email\"\r\n\r\n"
        "john.doe.%d@example.com\r\n------WebKitFormBoundary7MA4YWxkTrZu0gW\r\nContent-Disposition: form-data; "
        "name=\"name\"\r\n\r\nJohn\r\n------WebKitFormBoundary7MA4YWxkTrZu0gW--" % j
    )
    calls = [
        ("POST", payload, {"content-type": "multipart/form-data; boundary=----WebKitFormBoundary7MA4YWxkTrZu0gW", "x-powered-by": "openssl"}),
        ("GET", None, {"cache-control": "no-cache", "x-powered-by": "openssl"}),
    ]
    for method, data, headers in calls:
        try:
            response = requests.request(method, url, data=data, headers=headers, verify=ca, timeout=10)
            if 200 <= response.status_code < 300:
                ready.touch()
        except Exception:
            logging.error(traceback.format_exc())
    time.sleep(1)
