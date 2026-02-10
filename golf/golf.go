package main
import("fmt";"maps";"os";"regexp";"slices";"strings")
var r=regexp.MustCompile(`[^a-z0-9]+`)
func main(){
d,_:=os.ReadFile(os.Args[1]);s,_:=os.ReadFile("../stop_words.txt")
t:=map[string]bool{};for w:=range strings.SplitSeq(string(s),","){t[w]=true}
for c:='a';c<='z';c++{t[string(c)]=true}
f:=map[string]int{};for _,w:=range strings.Fields(r.ReplaceAllString(strings.ToLower(string(d))," ")){if!t[w]{f[w]++}}
k:=slices.Collect(maps.Keys(f));slices.SortFunc(k,func(a,b string)int{return f[b]-f[a]})
for _,w:=range k[:min(25,len(k))]{fmt.Println(w,"-",f[w])}}
