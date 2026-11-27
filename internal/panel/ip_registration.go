package panel
import (
	"crypto/subtle"
	"net"
	"net/http"
	"strings"
	"time"
)
func(s *Server)ipRegisterPage(w http.ResponseWriter,r *http.Request){
	ip:=clientIP(r)
	csrf,err:=randomToken(24);if err!=nil{http.Error(w,"temporary error",500);return}
	s.setCookie(w,"lord_ip_csrf",csrf,time.Now().Add(10*time.Minute),true)
	s.render(w,"ip-register",map[string]any{"IP":ip,"CSRF":csrf,"Success":r.URL.Query().Get("ok")=="1","Valid":net.ParseIP(ip)!=nil})
}
func(s *Server)ipRegister(w http.ResponseWriter,r *http.Request){
	r.Body=http.MaxBytesReader(w,r.Body,8<<10)
	if err:=r.ParseForm();err!=nil{http.Error(w,"invalid form",400);return}
	cookie,err:=r.Cookie("lord_ip_csrf")
	if err!=nil||subtle.ConstantTimeCompare([]byte(cookie.Value),[]byte(r.FormValue("csrf")))!=1{http.Error(w,"invalid CSRF token",403);return}
	ip:=clientIP(r)
	if !s.ipLimiter.Allow(ip) { http.Error(w,"IP registration is rate limited; try again later",http.StatusTooManyRequests); return }
	if net.ParseIP(ip)==nil{http.Error(w,"could not detect a valid client IP",400);return}
	if err=s.store.RegisterIP(ip);err!=nil{http.Error(w,"could not register IP: "+err.Error(),400);return}
	s.clearCookie(w,"lord_ip_csrf")
	http.Redirect(w,r,"/register-ip?ok=1",http.StatusSeeOther)
}
func clientIPDisplay(value string)string{return strings.TrimSpace(value)}
