package main
import("crypto/ed25519";"crypto/rand";"encoding/base64";"fmt")
func main(){
	pub,priv,err:=ed25519.GenerateKey(rand.Reader);if err!=nil{panic(err)}
	fmt.Println("# Keep the private key secret. Never commit it.")
	fmt.Println("LORD_SIGNING_PRIVATE_KEY="+base64.StdEncoding.EncodeToString(priv))
	fmt.Println("LORD_DNS_PUBLIC_KEY="+base64.StdEncoding.EncodeToString(pub))
}
