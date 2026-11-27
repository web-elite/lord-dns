package main
import (
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"
	"github.com/web-elite/lord-dns/internal/panel"
	"github.com/web-elite/lord-dns/internal/store"
)
func main(){
	dbPath:=env("LORD_DB_PATH","/var/lib/lord-dns/panel.db")
	st,err:=store.Open(dbPath);if err!=nil{log.Fatal(err)};defer st.Close()
	if err=st.EnsureAdmin(env("LORD_ADMIN_USER","admin"),os.Getenv("LORD_ADMIN_PASSWORD"));err!=nil{log.Fatal(err)}
	nodeToken:=os.Getenv("LORD_NODE_TOKEN")
	if len(nodeToken)<32{log.Fatal("LORD_NODE_TOKEN must be at least 32 characters")}
	privateKey,err:=parsePrivateKey(os.Getenv("LORD_SIGNING_PRIVATE_KEY"));if err!=nil{log.Fatal(err)}
	app:=panel.New(st,panel.Config{NodeToken:nodeToken,SigningKey:privateKey,CookieSecure:env("LORD_COOKIE_SECURE","true")!="false"})
	server:=&http.Server{Addr:env("LORD_PANEL_LISTEN","127.0.0.1:8787"),Handler:app.Handler(),ReadHeaderTimeout:5*time.Second,ReadTimeout:15*time.Second,WriteTimeout:20*time.Second,IdleTimeout:60*time.Second,MaxHeaderBytes:16<<10}
	ctx,stop:=signal.NotifyContext(context.Background(),os.Interrupt,syscall.SIGTERM);defer stop()
	go func(){<-ctx.Done();shutdownCtx,cancel:=context.WithTimeout(context.Background(),5*time.Second);defer cancel();_ = server.Shutdown(shutdownCtx)}()
	log.Printf("Lord DNS panel listening on %s",server.Addr)
	if err=server.ListenAndServe();err!=nil&&!errors.Is(err,http.ErrServerClosed){log.Fatal(err)}
}
func env(k,d string)string{if v:=strings.TrimSpace(os.Getenv(k));v!=""{return v};return d}
func parsePrivateKey(value string)(ed25519.PrivateKey,error){
	raw,err:=base64.StdEncoding.DecodeString(strings.TrimSpace(value));if err!=nil{return nil,err}
	if len(raw)!=ed25519.PrivateKeySize{return nil,errors.New("LORD_SIGNING_PRIVATE_KEY must be base64 of 64-byte Ed25519 private key")}
	return ed25519.PrivateKey(raw),nil
}
