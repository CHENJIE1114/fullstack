package main
import(
"time"
)
type Notes struct {
	ID          int     `json:"id"`
	UserID      int     `json:"userid"`
	Title       string  `json:"title"`
	Content     string  `json:"content"`
	Createdtime time.Time  `json:"createdtime"`
	Updatetime  time.Time  `json:"updatetime"`
	Cos         float64 `json:"cos"`
	Embedding   string  `json:"embedding"`
}

func main (){
	r:=api()
	r.Run("127.0.0.1:8091")
}