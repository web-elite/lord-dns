package panel
import (
	"crypto/ed25519"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"
	"github.com/web-elite/lord-dns/internal/store"
)
type pageData struct{Username string;CSRF string;Games []store.Game;Rules []store.Rule;IPs []store.IPRegistration;Version uint64;Error string;Success string}
type exportRule struct{
	Domain string `json:"domain"`
	RecordType string `json:"record_type"`
	Action string `json:"action"`
	Value string `json:"value"`
	Scope string `json:"scope"`
	ClientIP string `json:"client_ip,omitempty"`
	TTL uint32 `json:"ttl"`
	IncludeSubdomains bool `json:"include_subdomains"`
	Enabled bool `json:"enabled"`
}
type exportSnapshot struct{
	Version uint64 `json:"version"`
	GeneratedAt time.Time `json:"generated_at"`
	Rules []exportRule `json:"rules"`
}
func(s *Server)dashboard(w http.ResponseWriter,r *http.Request){
	session,ok:=s.requireSession(w,r);if !ok{return}
	user,err:=s.store.AdminByID(session.AdminID);if err!=nil{http.Error(w,"admin not found",500);return}
	data,err:=s.store.Dashboard();if err!=nil{http.Error(w,"database error",500);return}
	s.render(w,"dashboard",pageData{Username:user.Username,CSRF:session.CSRF,Games:data.Games,Rules:data.Rules,IPs:data.IPs,Version:data.Version,Error:r.URL.Query().Get("error"),Success:r.URL.Query().Get("ok")})
}
func(s *Server)addGame(w http.ResponseWriter,r *http.Request){
	session,ok:=s.requireSession(w,r);if !ok{return};if !s.parseProtectedForm(w,r,session){return}
	name:=strings.TrimSpace(r.FormValue("name"));slug:=slugify(r.FormValue("slug"))
	if len(name)<2||len(name)>100{http.Error(w,"game name must be 2..100 characters",400);return}
	if slug==""{slug="game"}
	if err:=s.store.CreateGame(name,slug);err!=nil{http.Error(w,"could not save game",500);return}
	http.Redirect(w,r,"/?ok=game-added",http.StatusSeeOther)
}
func(s *Server)deleteGame(w http.ResponseWriter,r *http.Request){
	session,ok:=s.requireSession(w,r);if !ok{return};if !s.parseProtectedForm(w,r,session){return}
	id,err:=strconv.ParseUint(r.PathValue("id"),10,64);if err!=nil||id==0{http.Error(w,"invalid id",400);return}
	if err=s.store.DeleteGame(id);err!=nil{http.Error(w,"could not delete game",500);return}
	http.Redirect(w,r,"/?ok=game-deleted",http.StatusSeeOther)
}
func(s *Server)addRule(w http.ResponseWriter,r *http.Request){
	session,ok:=s.requireSession(w,r);if !ok{return};if !s.parseProtectedForm(w,r,session){return}
	gameID,err:=strconv.ParseUint(r.FormValue("game_id"),10,64);if err!=nil||gameID==0{http.Error(w,"select a game",400);return}
	domain:=strings.TrimSuffix(strings.ToLower(strings.TrimSpace(r.FormValue("domain"))),".")
	if !validDomain(domain){http.Error(w,"invalid domain",400);return}
	recordType:=strings.ToUpper(r.FormValue("record_type"));if recordType!="A"&&recordType!="AAAA"{http.Error(w,"record type must be A or AAAA",400);return}
	action:=strings.ToLower(r.FormValue("action"));if action!="override"&&action!="block"{http.Error(w,"invalid action",400);return}
	scope:=strings.ToLower(r.FormValue("scope"));if scope!="public"&&scope!="registered"{http.Error(w,"invalid scope",400);return}
	value:=strings.TrimSpace(r.FormValue("value"))
	if action=="override"{
		ip:=net.ParseIP(value)
		if ip==nil||(recordType=="A"&&ip.To4()==nil)||(recordType=="AAAA"&&(ip.To4()!=nil||ip.To16()==nil)){http.Error(w,"answer IP does not match record type",400);return}
		value=ip.String()
	}else{value=""}
	client:=""
	if scope=="registered"{
		ip:=net.ParseIP(strings.TrimSpace(r.FormValue("client_ip")))
		if ip==nil{http.Error(w,"valid client IP is required for registered rules",400);return}
		client=ip.String()
	}
	ttl,_:=strconv.ParseUint(r.FormValue("ttl"),10,32);if ttl==0{ttl=60};if ttl>86400{http.Error(w,"TTL must be <= 86400",400);return}
	rule:=store.Rule{GameID:gameID,Domain:domain,RecordType:recordType,Action:action,Value:value,Scope:scope,ClientIP:client,TTL:uint32(ttl),IncludeSubdomains:r.FormValue("include_subdomains")=="on",Enabled:true}
	if err=s.store.CreateRule(rule);err!=nil{http.Error(w,"could not save rule: "+err.Error(),400);return}
	http.Redirect(w,r,"/?ok=rule-added",http.StatusSeeOther)
}
func(s *Server)toggleRule(w http.ResponseWriter,r *http.Request){
	session,ok:=s.requireSession(w,r);if !ok{return};if !s.parseProtectedForm(w,r,session){return}
	id,err:=strconv.ParseUint(r.PathValue("id"),10,64);if err!=nil||id==0{http.Error(w,"invalid id",400);return}
	if err=s.store.ToggleRule(id);err!=nil{http.Error(w,"could not update rule",500);return}
	http.Redirect(w,r,"/?ok=rule-updated",http.StatusSeeOther)
}
func(s *Server)deleteRule(w http.ResponseWriter,r *http.Request){
	session,ok:=s.requireSession(w,r);if !ok{return};if !s.parseProtectedForm(w,r,session){return}
	id,err:=strconv.ParseUint(r.PathValue("id"),10,64);if err!=nil||id==0{http.Error(w,"invalid id",400);return}
	if err=s.store.DeleteRule(id);err!=nil{http.Error(w,"could not delete rule",500);return}
	http.Redirect(w,r,"/?ok=rule-deleted",http.StatusSeeOther)
}
func(s *Server)parseProtectedForm(w http.ResponseWriter,r *http.Request,session store.Session)bool{
	r.Body=http.MaxBytesReader(w,r.Body,32<<10)
	if err:=r.ParseForm();err!=nil{http.Error(w,"invalid form",400);return false}
	if !s.validCSRF(r,session){http.Error(w,"invalid CSRF token",403);return false}
	return true
}
func(s *Server)exportConfig(w http.ResponseWriter,r *http.Request){
	got:=strings.TrimPrefix(r.Header.Get("Authorization"),"Bearer ")
	if len(got)!=len(s.cfg.NodeToken)||subtle.ConstantTimeCompare([]byte(got),[]byte(s.cfg.NodeToken))!=1{http.Error(w,"unauthorized",http.StatusUnauthorized);return}
	version,rules,err:=s.store.ConfigSnapshot();if err!=nil{http.Error(w,"database error",500);return}
	out:=exportSnapshot{Version:version,GeneratedAt:time.Now().UTC(),Rules:make([]exportRule,0,len(rules))}
	for _,r:=range rules{out.Rules=append(out.Rules,exportRule{Domain:r.Domain,RecordType:r.RecordType,Action:r.Action,Value:r.Value,Scope:r.Scope,ClientIP:r.ClientIP,TTL:r.TTL,IncludeSubdomains:r.IncludeSubdomains,Enabled:r.Enabled})}
	body,err:=json.Marshal(out);if err!=nil{http.Error(w,"serialization error",500);return}
	signature:=ed25519.Sign(s.cfg.SigningKey,body)
	w.Header().Set("Content-Type","application/json")
	w.Header().Set("Cache-Control","no-store")
	w.Header().Set("X-Lord-Signature",base64.StdEncoding.EncodeToString(signature))
	w.WriteHeader(http.StatusOK);_,_=w.Write(body)
}
func validDomain(v string)bool{
	if len(v)==0||len(v)>253||strings.Contains(v,".."){return false}
	for _,label:=range strings.Split(v,"."){if len(label)==0||len(label)>63||label[0]=='-'||label[len(label)-1]=='-'{return false};for _,c:=range label{if !((c>='a'&&c<='z')||(c>='0'&&c<='9')||c=='-'){return false}}}
	return true
}
func slugify(v string)string{
	v=strings.ToLower(strings.TrimSpace(v));var b strings.Builder;dash:=false
	for _,c:=range v{if (c>='a'&&c<='z')||(c>='0'&&c<='9'){b.WriteRune(c);dash=false}else if !dash&&b.Len()>0{b.WriteByte('-');dash=true}}
	return strings.Trim(b.String(),"-")
}

func(s *Server)deleteIP(w http.ResponseWriter,r *http.Request){
	session,ok:=s.requireSession(w,r);if !ok{return};if !s.parseProtectedForm(w,r,session){return}
	ip:=strings.TrimSpace(r.FormValue("ip"));if net.ParseIP(ip)==nil{http.Error(w,"invalid IP",400);return}
	if err:=s.store.DeleteIP(ip);err!=nil{http.Error(w,"could not delete registered IP",500);return}
	http.Redirect(w,r,"/?ok=ip-deleted",http.StatusSeeOther)
}
