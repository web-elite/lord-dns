package panel
import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"net"
	"net/http"
	"strings"
	"time"
	"golang.org/x/crypto/bcrypt"
	"github.com/web-elite/lord-dns/internal/store"
)
func randomToken(n int)(string,error){b:=make([]byte,n);if _,e:=rand.Read(b);e!=nil{return "",e};return hex.EncodeToString(b),nil}
func tokenHash(v string)string{h:=sha256.Sum256([]byte(v));return hex.EncodeToString(h[:])}
func(s *Server)loginPage(w http.ResponseWriter,r *http.Request){
	if _,ok:=s.currentSession(r);ok{http.Redirect(w,r,"/",http.StatusSeeOther);return}
	csrf,err:=randomToken(24);if err!=nil{http.Error(w,"temporary error",500);return}
	exp:=time.Now().Add(5*time.Minute);s.setCookie(w,"lord_login_csrf",csrf,exp,true)
	s.render(w,"login",map[string]any{"CSRF":csrf,"Error":r.URL.Query().Get("error")=="1"})
}
func(s *Server)login(w http.ResponseWriter,r *http.Request){
	if !s.loginLimiter.Allow(clientIP(r)) { http.Error(w,"too many login attempts; try again later",http.StatusTooManyRequests); return }
	r.Body=http.MaxBytesReader(w,r.Body,16<<10);if err:=r.ParseForm();err!=nil{http.Error(w,"invalid form",400);return}
	cookie,err:=r.Cookie("lord_login_csrf")
	if err!=nil||subtle.ConstantTimeCompare([]byte(cookie.Value),[]byte(r.FormValue("csrf")))!=1{http.Error(w,"invalid CSRF token",403);return}
	user,err:=s.store.AdminByUsername(strings.TrimSpace(r.FormValue("username")))
	if err!=nil||bcrypt.CompareHashAndPassword(user.PasswordHash,[]byte(r.FormValue("password")))!=nil{
		http.Redirect(w,r,"/login?error=1",http.StatusSeeOther);return
	}
	raw,err:=randomToken(32);if err!=nil{http.Error(w,"temporary error",500);return}
	csrf,err:=randomToken(24);if err!=nil{http.Error(w,"temporary error",500);return}
	expires:=time.Now().Add(12*time.Hour)
	if err=s.store.CreateSession(tokenHash(raw),store.Session{AdminID:user.ID,CSRF:csrf,ExpiresAt:expires});err!=nil{http.Error(w,"temporary error",500);return}
	s.setCookie(w,"lord_session",raw,expires,true);s.clearCookie(w,"lord_login_csrf")
	http.Redirect(w,r,"/",http.StatusSeeOther)
}
func(s *Server)currentSession(r *http.Request)(store.Session,bool){
	c,err:=r.Cookie("lord_session");if err!=nil||c.Value==""{return store.Session{},false}
	session,err:=s.store.SessionByHash(tokenHash(c.Value));if err!=nil{return store.Session{},false}
	return session,true
}
func(s *Server)requireSession(w http.ResponseWriter,r *http.Request)(store.Session,bool){
	session,ok:=s.currentSession(r);if !ok{http.Redirect(w,r,"/login",http.StatusSeeOther);return store.Session{},false}
	return session,true
}
func(s *Server)validCSRF(r *http.Request,session store.Session)bool{return subtle.ConstantTimeCompare([]byte(session.CSRF),[]byte(r.FormValue("csrf")))==1}
func(s *Server)logout(w http.ResponseWriter,r *http.Request){
	session,ok:=s.requireSession(w,r);if !ok{return}
	r.Body=http.MaxBytesReader(w,r.Body,8<<10)
	if r.ParseForm()!=nil||!s.validCSRF(r,session){http.Error(w,"invalid CSRF token",403);return}
	if c,e:=r.Cookie("lord_session");e==nil{_ = s.store.DeleteSession(tokenHash(c.Value))}
	s.clearCookie(w,"lord_session");http.Redirect(w,r,"/login",http.StatusSeeOther)
}
 
func clientIP(r *http.Request)string{
	host,_,err:=net.SplitHostPort(r.RemoteAddr);if err!=nil{host=r.RemoteAddr}
	peer:=net.ParseIP(strings.Trim(host,"[]"));if peer==nil{return ""}
	if peer.IsLoopback(){if forwarded:=net.ParseIP(strings.TrimSpace(r.Header.Get("X-Real-IP")));forwarded!=nil{return forwarded.String()}}
	return peer.String()
}
