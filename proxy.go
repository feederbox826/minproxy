package main

import (
	"log"
	"net/http"
	"os"
	"io"
	"strings"
	
	"github.com/elazarl/goproxy"
)
func lookupEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}

func main() {
	PROXY_AUTH := os.Getenv("PROXY_AUTH")
	SECURE_PORT := lookupEnv("SECURE_PORT", "8080")
	INSECURE_PORT := lookupEnv("INSECURE_PORT", "8081")
	PROXY_CERT := lookupEnv("PROXY_CERT", "proxy.crt")
	PROXY_KEY := lookupEnv("PROXY_KEY", "proxy.key")
	proxy := goproxy.NewProxyHttpServer()

	proxy.OnRequest().HandleConnect(goproxy.FuncHttpsHandler(func(host string, ctx *goproxy.ProxyCtx) (*goproxy.ConnectAction, string) {
		// auth check
		auth := ctx.Req.Header.Get("Proxy-Authorization")
		if PROXY_AUTH != "" && auth != "Basic " + PROXY_AUTH {
			resp := goproxy.NewResponse(ctx.Req, goproxy.ContentTypeText, http.StatusForbidden, "Access Denied")
			ctx.Resp = resp
			return goproxy.RejectConnect, host
		}
		// block localhost
		if goproxy.IsLocalHost(ctx.Req, ctx) {
			resp := goproxy.NewResponse(ctx.Req, goproxy.ContentTypeText, http.StatusForbidden, "Forbidden")
			ctx.Resp = resp
			return goproxy.RejectConnect, host
		}
		// only allow http(s)
		if strings.HasSuffix(host, ":80") || strings.HasSuffix(host, ":443") {
			return goproxy.OkConnect, host
		}
		resp := goproxy.NewResponse(ctx.Req, goproxy.ContentTypeText, http.StatusForbidden, "Only HTTP/HTTPS allowed")
		ctx.Resp = resp
		return goproxy.RejectConnect, host
	}))

	
	log.Println("Starting minproxy on " + SECURE_PORT + " (TLS) and " + INSECURE_PORT + " (no TLS)")
	go func() {
		httpsSrv := &http.Server{
			Addr: ":" + SECURE_PORT,
			Handler: proxy,
			ErrorLog: log.New(io.Discard, "", 0),
		}
		log.Fatal(httpsSrv.ListenAndServeTLS(PROXY_CERT, PROXY_KEY))
	}()
	go func() {
		httpSrv := &http.Server{
			Addr: ":" + INSECURE_PORT,
			Handler: proxy,
			ErrorLog: log.New(io.Discard, "", 0),
		}
		log.Fatal(httpSrv.ListenAndServe())
	}()
	select {}
}
