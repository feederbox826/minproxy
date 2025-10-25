# minproxy

tiny go http(s) forward proxy with no logging. Since everything else was too verbose and/ broke HTTPS CONNECT

env
```
PROXY_AUTH: base64 encoded basic auth (user:pass)
SECURE_PORT: port for https proxy
INSECURE_PORT: port for http proxy
PROXY_CERT: path to TLS cert
PROXY_KEY: path to TLS key
```