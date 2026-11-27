package panel
import (
	"crypto/ed25519"
	"embed"
	"html/template"
	"io"
	"net/http"
	"path"
	"time"
	"github.com/web-elite/lord-dns/internal/store"
)
//go:embed templates/*
var assets embed.FS
type Config struct{NodeToken string;SigningKey ed25519.PrivateKey;CookieSecure bool}
type Server struct{store *store.Store;cfg Config;mux *http.ServeMux;loginLimiter *requestLimiter;ipLimiter *requestLimiter}
func New(st *store.Store,cfg Config)*Server{s:=&Server{store:st,cfg:cfg,mux:http.NewServeMux(),loginLimiter:newRequestLimiter(8,time.Minute,4096),ipLimiter:newRequestLimiter(1,30*time.Second,4096)};s.routes();return s}
func(s *Server)Handler()http.Handler{return s.securityHeaders(s.mux)}
func(s *Server)routes(){
	s.mux.HandleFunc("GET /healthz",s.health)
	s.mux.HandleFunc("GET /static/",s.static)
	s.mux.HandleFunc("GET /register-ip",s.ipRegisterPage)
	s.mux.HandleFunc("POST /register-ip",s.ipRegister)
	s.mux.HandleFunc("GET /login",s.loginPage)
	s.mux.HandleFunc("POST /login",s.login)
	s.mux.HandleFunc("POST /logout",s.logout)
	s.mux.HandleFunc("GET /",s.dashboard)
	s.mux.HandleFunc("POST /games",s.addGame)
	s.mux.HandleFunc("POST /games/{id}/delete",s.deleteGame)
	s.mux.HandleFunc("POST /rules",s.addRule)
	s.mux.HandleFunc("POST /rules/{id}/toggle",s.toggleRule)
	s.mux.HandleFunc("POST /rules/{id}/delete",s.deleteRule)
	s.mux.HandleFunc("POST /ips/delete",s.deleteIP)
	s.mux.HandleFunc("GET /api/v1/config",s.exportConfig)
}
func(s *Server)render(w http.ResponseWriter,name string,data any){
	t,err:=template.ParseFS(assets,"templates/layout.html","templates/"+name+".html")
	if err!=nil{http.Error(w,"template error",500);return}
	w.Header().Set("Content-Type","text/html; charset=utf-8")
	if err=t.ExecuteTemplate(w,"layout",data);err!=nil{http.Error(w,"render error",500)}
}
func(s *Server)static(w http.ResponseWriter,r *http.Request){
	if path.Base(r.URL.Path)!="app.css"{http.NotFound(w,r);return}
	f,err:=assets.Open("templates/app.css");if err!=nil{http.NotFound(w,r);return};defer f.Close()
	w.Header().Set("Content-Type","text/css; charset=utf-8")
	_,_=io.Copy(w,f)
}
func(s *Server)health(w http.ResponseWriter,r *http.Request){w.Header().Set("Content-Type","application/json");_,_=w.Write([]byte("{\"status\":\"ok\"}"))}
func(s *Server)securityHeaders(next http.Handler)http.Handler{return http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
	w.Header().Set("X-Content-Type-Options","nosniff")
	w.Header().Set("X-Frame-Options","DENY")
	w.Header().Set("Referrer-Policy","same-origin")
	w.Header().Set("Content-Security-Policy","default-src 'self'; style-src 'self'; form-action 'self'; base-uri 'none'; frame-ancestors 'none'")
	w.Header().Set("Permissions-Policy","camera=(), microphone=(), geolocation=()")
	next.ServeHTTP(w,r)
})}
func(s *Server)setCookie(w http.ResponseWriter,name,value string,expires time.Time,httpOnly bool){
	http.SetCookie(w,&http.Cookie{Name:name,Value:value,Path:"/",Expires:expires,MaxAge:int(time.Until(expires).Seconds()),HttpOnly:httpOnly,Secure:s.cfg.CookieSecure,SameSite:http.SameSiteStrictMode})
}
func(s *Server)clearCookie(w http.ResponseWriter,name string){http.SetCookie(w,&http.Cookie{Name:name,Value:"",Path:"/",MaxAge:-1,HttpOnly:true,Secure:s.cfg.CookieSecure,SameSite:http.SameSiteStrictMode})}
