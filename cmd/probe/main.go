//go:build js && wasm
package main
import ("context";"crypto/rand";"encoding/json";"net/http";"syscall/js";"time"
"github.com/qtorb/9xadn/adapter/github";"github.com/qtorb/9xadn/app";"github.com/qtorb/9xadn/projectes";"github.com/qtorb/9xadn/vista")
type jr struct{t projectes.Trajectory; s projectes.Store}
func (j *jr) CreateV2(t projectes.Trajectory)(string,error){j.t=t;j.s=projectes.Store{};return "0",nil}
func (j *jr) LoadV2(string)(projectes.Trajectory,projectes.Store,string,error){return j.t,j.s,"0",nil}
func (j *jr) AppendV2(_,_ string,e []projectes.Event,n []projectes.Node)(string,error){j.t.Events=append(j.t.Events,e...);for _,x:=range n{j.s[projectes.NodeHash(x)]=x};return "1",nil}
type rt struct{}
func (rt) RoundTrip(r *http.Request)(*http.Response,error){r=r.Clone(r.Context());r.Header=http.Header{"Accept":{"application/vnd.github+json"},"js.fetch:redirect":{"manual"},"js.fetch:credentials":{"omit"}};return http.DefaultTransport.RoundTrip(r)}
type ck struct{}
func (ck) Today() int {return int(time.Now().Unix()/86400)}
func main(){
 repo:=js.Global().Get("REPO").String()
 out:=func(v any){b,_:=json.Marshal(v);js.Global().Set("OUT",string(b))}
 c,err:=github.New(github.Options{Repos:[]string{repo},Transport:rt{}}); if err!=nil{out(err.Error());return}
 j:=&jr{}
 t,err:=app.CrearProjectes(j,rand.Reader,[]string{"github:"+repo}); if err!=nil{out(err.Error());return}
 s:=time.Now()
 r,err:=app.CicleProjectes(context.Background(),j,c,ck{},t.XenID,projectes.ModeList); if err!=nil{out(err.Error());return}
 _,verr:=app.VerificarV2(j,t.XenID)
 raw,_:=json.Marshal(j.t); raw2,_:=json.Marshal(j.s)
 out(map[string]any{"res":r.Requests,"fail":r.Failures,"props":len(r.Proposals),"verify":verr==nil,"ms":time.Since(s).Milliseconds(),"bytes":len(raw)+len(raw2),"day":vista.Build(j.t,j.s,vista.Options{Day:ck{}.Today()})})
}
