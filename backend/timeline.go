package timeline
import "errors"
func MapSourceTick(start,duration,sourceIn,speed,tick int64)(int64,bool,error){if duration<=0||speed<=0{return 0,false,errors.New("duration and speed must be positive")};if tick<start||tick>=start+duration{return 0,false,nil};return sourceIn+((tick-start)*speed)/1000000,true,nil}
func InterpolateMilli(a,b,t int64)(int64,error){if t<0||t>1000{return 0,errors.New("progress out of range")};return a+((b-a)*t)/1000,nil}
func SceneCutScorePermille(a,b []int64)(int64,error){if len(a)==0||len(a)!=len(b){return 0,errors.New("histogram lengths invalid")};var A,B int64;for _,v:=range a{if v<0{return 0,errors.New("negative count")};A+=v};for _,v:=range b{if v<0{return 0,errors.New("negative count")};B+=v};if A==0||B==0{return 0,errors.New("empty histogram")};var d int64;for i:=range a{x,y:=a[i]*B,b[i]*A;if x>=y{d+=x-y}else{d+=y-x}};den:=A*B;return (500*d+den/2)/den,nil}
