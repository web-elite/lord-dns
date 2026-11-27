package store
import (
	"encoding/binary"
	"encoding/json"
	"errors"
	"net"
	"os"
	"path/filepath"
	"sort"
	"time"
	"go.etcd.io/bbolt"
	"golang.org/x/crypto/bcrypt"
)
var (
	bAdmins=[]byte("admins")
	bSessions=[]byte("sessions")
	bGames=[]byte("games")
	bRules=[]byte("rules")
	bIPs=[]byte("client_ips")
	bMeta=[]byte("meta")
)
type Store struct{db *bbolt.DB}
type Admin struct{ID uint64;Username string;PasswordHash []byte;CreatedAt time.Time}
type Session struct{AdminID uint64;CSRF string;ExpiresAt time.Time}
type Game struct{ID uint64;Name string;Slug string;Enabled bool;CreatedAt time.Time}
type IPRegistration struct{IP string;FirstSeen time.Time;LastSeen time.Time}
type Rule struct{
	ID uint64 `json:"id"`
	GameID uint64 `json:"game_id"`
	Domain string `json:"domain"`
	RecordType string `json:"record_type"`
	Action string `json:"action"`
	Value string `json:"value"`
	Scope string `json:"scope"`
	ClientIP string `json:"client_ip,omitempty"`
	TTL uint32 `json:"ttl"`
	IncludeSubdomains bool `json:"include_subdomains"`
	Enabled bool `json:"enabled"`
	GameName string `json:"-"`
	CreatedAt time.Time `json:"-"`
}
type Dashboard struct{Games []Game;Rules []Rule;IPs []IPRegistration;Version uint64}
func Open(path string)(*Store,error){
	if path!=":memory:"{if err:=os.MkdirAll(filepath.Dir(path),0750);err!=nil{return nil,err}}
	db,err:=bbolt.Open(path,0600,&bbolt.Options{Timeout:2*time.Second,InitialMmapSize:16<<20})
	if err!=nil{return nil,err}
	s:=&Store{db:db}
	if err=s.db.Update(func(tx *bbolt.Tx)error{
		for _,name:=range [][]byte{bAdmins,bSessions,bGames,bRules,bIPs,bMeta}{if _,e:=tx.CreateBucketIfNotExists(name);e!=nil{return e}}
		meta:=tx.Bucket(bMeta);if meta.Get([]byte("config_version"))==nil{if e:=meta.Put([]byte("config_version"),u64(1));e!=nil{return e}}
		for _,key:=range [][]byte{[]byte("next_game_id"),[]byte("next_rule_id")}{if meta.Get(key)==nil{if e:=meta.Put(key,u64(1));e!=nil{return e}}}
		return nil
	});err!=nil{db.Close();return nil,err}
	return s,nil
}
func(s *Store)Close()error{return s.db.Close()}
func(s *Store)EnsureAdmin(username,password string)error{
	if username==""{return errors.New("admin username cannot be empty")}
	var exists bool
	if err:=s.db.View(func(tx *bbolt.Tx)error{exists=tx.Bucket(bAdmins).Stats().KeyN>0;return nil});err!=nil{return err}
	if exists{return nil}
	if len(password)<12{return errors.New("first boot requires LORD_ADMIN_PASSWORD with at least 12 characters")}
	hash,err:=bcrypt.GenerateFromPassword([]byte(password),bcrypt.DefaultCost);if err!=nil{return err}
	return s.db.Update(func(tx *bbolt.Tx)error{
		b:=tx.Bucket(bAdmins);if b.Stats().KeyN>0{return nil}
		return putJSON(b,u64(1),Admin{ID:1,Username:username,PasswordHash:hash,CreatedAt:time.Now().UTC()})
	})
}
func(s *Store)AdminByUsername(username string)(Admin,error){
	var out Admin
	err:=s.db.View(func(tx *bbolt.Tx)error{return tx.Bucket(bAdmins).ForEach(func(_,v []byte)error{var a Admin;if err:=json.Unmarshal(v,&a);err!=nil{return err};if a.Username==username{out=a};return nil})})
	if err!=nil{return out,err};if out.ID==0{return out,errors.New("admin not found")};return out,nil
}
func(s *Store)AdminByID(id uint64)(Admin,error){
	var out Admin
	err:=s.db.View(func(tx *bbolt.Tx)error{raw:=tx.Bucket(bAdmins).Get(u64(id));if raw==nil{return errors.New("admin not found")};return json.Unmarshal(raw,&out)})
	return out,err
}
func(s *Store)CreateSession(hash string,session Session)error{return s.db.Update(func(tx *bbolt.Tx)error{return putJSON(tx.Bucket(bSessions),[]byte(hash),session)})}
func(s *Store)SessionByHash(hash string)(Session,error){
	var out Session
	err:=s.db.View(func(tx *bbolt.Tx)error{v:=tx.Bucket(bSessions).Get([]byte(hash));if v==nil{return errors.New("session not found")};return json.Unmarshal(v,&out)})
	if err==nil&&time.Now().After(out.ExpiresAt){_ = s.DeleteSession(hash);return out,errors.New("session expired")}
	return out,err
}
func(s *Store)DeleteSession(hash string)error{return s.db.Update(func(tx *bbolt.Tx)error{return tx.Bucket(bSessions).Delete([]byte(hash))})}
func(s *Store)RegisterIP(value string)error{
	ip:=net.ParseIP(value);if ip==nil{return errors.New("invalid IP address")};value=ip.String()
	return s.db.Update(func(tx *bbolt.Tx)error{
		b:=tx.Bucket(bIPs);now:=time.Now().UTC()
		if raw:=b.Get([]byte(value));raw!=nil{var item IPRegistration;if err:=json.Unmarshal(raw,&item);err!=nil{return err};item.LastSeen=now;return putJSON(b,[]byte(value),item)}
		if b.Stats().KeyN>=10000{return errors.New("registered IP capacity reached")}
		return putJSON(b,[]byte(value),IPRegistration{IP:value,FirstSeen:now,LastSeen:now})
	})
}
func(s *Store)DeleteIP(value string)error{
	ip:=net.ParseIP(value);if ip==nil{return errors.New("invalid IP address")};value=ip.String()
	return s.db.Update(func(tx *bbolt.Tx)error{
		if err:=tx.Bucket(bIPs).Delete([]byte(value));err!=nil{return err}
		rules:=tx.Bucket(bRules);var keys [][]byte
		if err:=rules.ForEach(func(k,v []byte)error{var r Rule;if e:=json.Unmarshal(v,&r);e!=nil{return e};if r.Scope=="registered"&&r.ClientIP==value{keys=append(keys,append([]byte(nil),k...))};return nil});err!=nil{return err}
		for _,k:=range keys{if err:=rules.Delete(k);err!=nil{return err}}
		return bump(tx.Bucket(bMeta))
	})
}
func(s *Store)CreateGame(name,slug string)error{
	return s.db.Update(func(tx *bbolt.Tx)error{
		meta:=tx.Bucket(bMeta);id:=readU64(meta.Get([]byte("next_game_id")));if id==0{id=1}
		if err:=putJSON(tx.Bucket(bGames),u64(id),Game{ID:id,Name:name,Slug:slug,Enabled:true,CreatedAt:time.Now().UTC()});err!=nil{return err}
		if err:=meta.Put([]byte("next_game_id"),u64(id+1));err!=nil{return err};return bump(meta)
	})
}
func(s *Store)CreateRule(r Rule)error{
	return s.db.Update(func(tx *bbolt.Tx)error{
		if tx.Bucket(bGames).Get(u64(r.GameID))==nil{return errors.New("game not found")}
		meta:=tx.Bucket(bMeta);id:=readU64(meta.Get([]byte("next_rule_id")));if id==0{id=1}
		r.ID=id;r.CreatedAt=time.Now().UTC();if r.TTL==0{r.TTL=60}
		if err:=putJSON(tx.Bucket(bRules),u64(id),r);err!=nil{return err}
		if err:=meta.Put([]byte("next_rule_id"),u64(id+1));err!=nil{return err};return bump(meta)
	})
}
func(s *Store)DeleteRule(id uint64)error{return s.db.Update(func(tx *bbolt.Tx)error{if err:=tx.Bucket(bRules).Delete(u64(id));err!=nil{return err};return bump(tx.Bucket(bMeta))})}
func(s *Store)ToggleRule(id uint64)error{
	return s.db.Update(func(tx *bbolt.Tx)error{
		b:=tx.Bucket(bRules);raw:=b.Get(u64(id));if raw==nil{return errors.New("rule not found")}
		var r Rule;if err:=json.Unmarshal(raw,&r);err!=nil{return err};r.Enabled=!r.Enabled
		if err:=putJSON(b,u64(id),r);err!=nil{return err};return bump(tx.Bucket(bMeta))
	})
}
func(s *Store)DeleteGame(id uint64)error{
	return s.db.Update(func(tx *bbolt.Tx)error{
		if err:=tx.Bucket(bGames).Delete(u64(id));err!=nil{return err}
		b:=tx.Bucket(bRules);var keys [][]byte
		if err:=b.ForEach(func(k,v []byte)error{var r Rule;if e:=json.Unmarshal(v,&r);e!=nil{return e};if r.GameID==id{keys=append(keys,append([]byte(nil),k...))};return nil});err!=nil{return err}
		for _,k:=range keys{if err:=b.Delete(k);err!=nil{return err}}
		return bump(tx.Bucket(bMeta))
	})
}
func(s *Store)Dashboard()(Dashboard,error){
	out:=Dashboard{Games:[]Game{},Rules:[]Rule{},IPs:[]IPRegistration{}}
	err:=s.db.View(func(tx *bbolt.Tx)error{
		meta:=tx.Bucket(bMeta);out.Version=readU64(meta.Get([]byte("config_version")))
		games:=map[uint64]Game{}
		if err:=tx.Bucket(bGames).ForEach(func(_,v []byte)error{var g Game;if e:=json.Unmarshal(v,&g);e!=nil{return e};games[g.ID]=g;out.Games=append(out.Games,g);return nil});err!=nil{return err}
		if err:=tx.Bucket(bRules).ForEach(func(_,v []byte)error{var r Rule;if e:=json.Unmarshal(v,&r);e!=nil{return e};if g,ok:=games[r.GameID];ok{r.GameName=g.Name};out.Rules=append(out.Rules,r);return nil});err!=nil{return err}
		return tx.Bucket(bIPs).ForEach(func(_,v []byte)error{var item IPRegistration;if e:=json.Unmarshal(v,&item);e!=nil{return e};out.IPs=append(out.IPs,item);return nil})
	})
	sort.Slice(out.Games,func(i,j int)bool{return out.Games[i].ID<out.Games[j].ID})
	sort.Slice(out.Rules,func(i,j int)bool{return out.Rules[i].ID>out.Rules[j].ID})
	sort.Slice(out.IPs,func(i,j int)bool{return out.IPs[i].LastSeen.After(out.IPs[j].LastSeen)})
	return out,err
}
func(s *Store)ConfigSnapshot() (uint64,[]Rule,error){
	out:=[]Rule{};var version uint64
	err:=s.db.View(func(tx *bbolt.Tx)error{
		version=readU64(tx.Bucket(bMeta).Get([]byte("config_version")))
		return tx.Bucket(bRules).ForEach(func(_,v []byte)error{var r Rule;if e:=json.Unmarshal(v,&r);e!=nil{return e};out=append(out,r);return nil})
	})
	sort.Slice(out,func(i,j int)bool{return out[i].ID<out[j].ID})
	return version,out,err
}
func bump(meta *bbolt.Bucket)error{return meta.Put([]byte("config_version"),u64(readU64(meta.Get([]byte("config_version")))+1))}
func putJSON(b *bbolt.Bucket,key []byte,v any)error{raw,e:=json.Marshal(v);if e!=nil{return e};return b.Put(key,raw)}
func u64(v uint64)[]byte{b:=make([]byte,8);binary.BigEndian.PutUint64(b,v);return b}
func readU64(b []byte)uint64{if len(b)!=8{return 0};return binary.BigEndian.Uint64(b)}
