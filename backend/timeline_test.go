package timeline
import "testing"
func TestGolden(t *testing.T){v,ok,e:=MapSourceTick(90000,180000,45000,1000000,135000);if e!=nil||!ok||v!=90000{t.Fatalf("mapping: %d %v %v",v,ok,e)};s,e:=SceneCutScorePermille([]int64{100,0},[]int64{0,100});if e!=nil||s!=1000{t.Fatalf("scene score %d %v",s,e)};x,e:=InterpolateMilli(-1000,1000,500);if e!=nil||x!=0{t.Fatalf("interpolation %d %v",x,e)}}
