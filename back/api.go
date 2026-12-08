package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"github.com/gin-gonic/gin"
	_ "github.com/go-sql-driver/mysql"
	"github.com/golang-jwt/jwt/v5"
	"github.com/gorilla/websocket"
	"log"
	"math"
	"net/http"
	"os"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

type NameP struct {
	Name     string `json:"name"`
	Password string `json:"pw"`
}
type Claims struct {
	Userid int `json:"useid"`
	jwt.RegisteredClaims
}
type Cfg struct {
	MySQLDSN        string `json:"mysql_dsn"`
	Secret          string `json:"jwt_secret"`
	EmbeddingAPIKey string `json:"embedding_api_key"`
	PublicOrigin    string `json:"public_origin"`
}

var cfg Cfg

type Embedding struct {
	Em []float64 `json:"em"`
}

func api() *gin.Engine {
	data, err4 := os.ReadFile("config.json")
	if err4 != nil {
		log.Fatal("cannot read config.json from the back directory; copy config.example.json first")
	}

	err5 := json.Unmarshal(data, &cfg)
	if err5 != nil {
		log.Fatal("invalid config.json")
	}

	if cfg.MySQLDSN == "" || len(cfg.Secret) < 32 || cfg.EmbeddingAPIKey == "" {
		log.Fatal("config.json requires mysql_dsn, a jwt_secret of at least 32 bytes, and embedding_api_key")
	}
	db, err := sql.Open("mysql", cfg.MySQLDSN)
	if err != nil {
		log.Fatal("invalid MySQL connection configuration")
	}
	r := gin.Default()

	r.GET("/api/islog", func(c *gin.Context) {
		_, err := getid(c)
		if err != nil {
			c.Status(401)
		} else {
			c.Status(200)
		}

	})

	r.POST("/api/or", func(c *gin.Context) {
		var tzhi NameP
		err := c.ShouldBindJSON(&tzhi)
		if err != nil {
			c.JSON(400, gin.H{
				"error": "error in login",
			})
		}
		tpass := ""
		var id int
		err2 := db.QueryRow(`select password,id from users where 
	 username=?`, tzhi.Name).Scan(&tpass, &id)

		if errors.Is(err2, sql.ErrNoRows) {
			result, err := db.Exec(`insert into users(username,password)
		values(?,?)`, tzhi.Name, tzhi.Password)
			if err != nil {
				c.Status(400)
			}
			newid, err := result.LastInsertId()
			id = int(newid)
		} else if err2 != nil {
			c.JSON(400, gin.H{
				"error": "registe_err",
			})
			return
		} else if tzhi.Password != tpass {
			c.JSON(400, gin.H{
				"error": "err_password",
			})
			return
		}
		claims := Claims{
			Userid: id,
			RegisteredClaims: jwt.RegisteredClaims{
				ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
				IssuedAt:  jwt.NewNumericDate(time.Now()),
			},
		}
		token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
		tokentext, err6 := token.SignedString([]byte(cfg.Secret))
		if err6 != nil {
			log.Fatal("err in token")
		}

		c.SetSameSite(http.SameSiteLaxMode)
		c.SetCookie("login", tokentext, 24*60*60, "/", "", false, true)
		c.JSON(200, map[string]any{
			"userid": id,
		})

	})

	r.POST("/api/logout", func(c *gin.Context) {
		c.SetCookie(
			"login",
			"",
			-1,
			"/",
			"",
			false,
			true,
		)

		c.Status(200)
	})

	r.POST("/api/load", func(c *gin.Context) {
		type Ques struct {
			Q string `json:"question"`
		}
		var ques Ques
		err := c.ShouldBindJSON(&ques)

		if err != nil {
			log.Print("err in load note")
			c.Status(400)
			return
		}
		var quesfloat []float64
		if strings.TrimSpace(ques.Q) != "" {
			err, quesfloat = rag(ques.Q)
			if err != nil {
				log.Print("err in load note")
				c.Status(400)
				return
			}
		}
		var notes []Notes
		id, err := getid(c)
		order := ` select id,userid,content,title,created_at,updated_at,embedding
		 from notes where userid =?;`
		result, err := db.Query(order, id)

		if err != nil {
			log.Print("err in load note")
			c.Status(400)
			return
		}
		defer result.Close()
		for result.Next() {
			var tnote Notes
			err = result.Scan(&tnote.ID, &tnote.UserID, &tnote.Content, &tnote.Title,
				&tnote.Createdtime, &tnote.Updatetime, &tnote.Embedding)
			if err != nil {
				log.Print("err in scan note: ", err)
				continue
			}
			notes = append(notes, tnote)
			index := len(notes) - 1

			if strings.TrimSpace(ques.Q) != "" {
				var t1 Embedding
				err = json.Unmarshal([]byte(notes[index].Embedding), &t1)
				if err != nil {

					notes[index].Cos = 0
					continue
				}
				confloat := t1.Em
				if len(confloat) == 0 || len(confloat) != len(quesfloat) {
					notes[index].Cos = 0
					continue
				}
				sum1 := 0.0
				sum2 := 0.0
				sum3 := 0.0
				for index1 := range quesfloat {
					sum1 += confloat[index1] * quesfloat[index1]
					sum2 += confloat[index1] * confloat[index1]
					sum3 += quesfloat[index1] * quesfloat[index1]
				}
				tfin := (math.Sqrt(sum2) * math.Sqrt(sum3))
				if tfin == 0 {
					notes[index].Cos = 0
					continue
				}
				fin := sum1 / tfin
				notes[index].Cos = fin
			}
			if strings.TrimSpace(ques.Q) == "" {
				notes[index].Cos = 0
			}
		}

		sort.SliceStable(notes, func(i, j int) bool {
			return notes[i].Cos > notes[j].Cos
		})

		if err = result.Err(); err != nil {
			log.Print("err while reading notes")
			c.Status(400)
			return
		}

		c.JSON(200, gin.H{
			"data": notes,
		})
	})

	r.POST("/api/add", func(c *gin.Context) {
		id, err := getid(c)
		if err != nil {
			c.Status(400)
			return
		}
		type Addnote struct {
			Text    string `json:"text"`
			Content string `json:"content"`
		}
		var addnote Addnote
		err = c.ShouldBindJSON(&addnote)
		if err != nil {
			c.Status(400)
			return
		}
		err, embedding := rag(addnote.Content)
		em1 := Embedding{
			Em: embedding,
		}
		byteembedd, err := json.Marshal(em1)
		order := "insert into notes(userid,content,title,embedding)values(?,?,?,?);"
		_, err = db.Exec(order, id, addnote.Content, addnote.Text, string(byteembedd))
		if err != nil {
			c.Status(400)
			return
		}
		c.Status(200)
	})

	r.PUT("/api/edit", func(c *gin.Context) {
		var note Notes

		err := c.ShouldBindJSON(&note)
		if err != nil {
			c.Status(400)
			return
		}

		userID, err := getid(c)
		if err != nil {
			c.Status(401)
			return
		}

		err, embedding := rag(note.Content)
		if err != nil {
			c.Status(400)
			return
		}

		embeddingJSON, err := json.Marshal(Embedding{
			Em: embedding,
		})
		if err != nil {
			c.Status(500)
			return
		}

		order := `
        update notes
        set title=?, content=?, embedding=?
        where id=? and userid=?
    `

		_, err = db.Exec(
			order,
			note.Title,
			note.Content,
			string(embeddingJSON),
			note.ID,
			userID,
		)
		if err != nil {
			c.Status(400)
			return
		}

		c.Status(200)
	})

	r.PUT("/api/delete/:id1", func(c *gin.Context) {

		tid := c.Param("id1")
		id, err := strconv.Atoi(tid)
		order := `delete from notes where id=?`
		_, err = db.Exec(order, id)
		if err != nil {
			c.Status(400)
			return
		}
		c.Status(200)

	})

	r.POST("/api/deletehis", func(c *gin.Context) {
		type A struct {
			Userid int `json:"userid"`
		}
		var a A
		err := c.ShouldBindJSON(&a)
		if err != nil {
			c.Status(400)
			return
		}
		order := `update  users set messagestartid =
		(select coalesce(max(id),0)+1 from chat) where id= ?`
		_, err = db.Exec(order, a.Userid)
		c.Status(200)

	})

	var mu sync.Mutex
	type Chat struct {
		Type1   string    `json:"type"`
		Content string    `json:"content"`
		Time    time.Time `json:"time"`
		Name    string    `json:"name"`
		Count   int       `json:"count"`
		Userid  int       `json:"userid"`
	}
	type Send struct {
		Conn    *websocket.Conn
		Message chan Chat
	}
	clients := map[*Send]bool{}
	messages := make(chan Chat, 20)
	upgrader := websocket.Upgrader{
		CheckOrigin: func(r *http.Request) bool {
			origin := r.Header.Get("Origin")
			return origin == "http://127.0.0.1:5188" || (cfg.PublicOrigin != "" && origin == cfg.PublicOrigin)
		},
	}

	go func() {
		for message := range messages {

			mu.Lock()
			message.Count = len(clients)

			message.Time = time.Now()

			for client := range clients {
				select {
				case client.Message <- message:
				case <-time.After(time.Second * 1):
				}

			}
			mu.Unlock()
			order0 := `insert into chat(type,content,time,name,count,userid)
			values(?,?,?,?,?,?)`
			_, err := db.Exec(order0, message.Type1, message.Content,
				message.Time, message.Name, message.Count, message.Userid)
			if err != nil {
				continue
			}
		}
	}()
	send := func(index *websocket.Conn, send chan Chat) {
		ticker := time.NewTicker(5 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				err := index.WriteControl(
					websocket.PingMessage,
					nil,
					time.Now().Add(5*time.Second),
				)
				if err != nil {
					return
				}
			case tchat, ok := <-send:
				if !ok {
					return
				}
				err := index.WriteJSON(tchat)
				if err != nil {
					return
				}
			}
		}
	}
	r.GET("/api/chat", func(c *gin.Context) {
		var userid int
		conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
		if err != nil {
			return
		}
		var login Chat
		err = conn.ReadJSON(&login)

		if err != nil {
			return
		}

		userid = login.Userid
		defer conn.Close()

		conn.SetReadDeadline(time.Now().Add(20 * time.Second))
		conn.SetPongHandler(
			func(_ string) error {
				return conn.SetReadDeadline(time.Now().Add(20 * time.Second))
			},
		)

		type Historyc struct {
			H []Chat `json:"historychats"`
		}

		var messagestartid int
		order1 := `select messagestartid from users where id=? `
		err = db.QueryRow(order1, userid).Scan(&messagestartid)
		if err != nil {
			return
		}
		if messagestartid == -1 {
			order4 := ` update users set messagestartid =
			(select coalesce(max(id),1) from chat) 
			where id =?`
			_, err = db.Exec(order4, userid)
			if err != nil {
				return
			}
			err = conn.WriteJSON(Historyc{})
		} else {
			var historychats []Chat
			order2 := `select type,content,time,name,count,userid from chat where id>=?
			order by id asc`
			rows, err := db.Query(order2, messagestartid)
			if err != nil {
				return
			}
			defer rows.Close()
			for rows.Next() {
				var tchat Chat
				err = rows.Scan(&tchat.Type1, &tchat.Content,
					&tchat.Time, &tchat.Name, &tchat.Count, &tchat.Userid)
				if err != nil {
					return
				}
				historychats = append(historychats, tchat)
			}
			if rows.Err() != nil {
				return
			}
			His := Historyc{
				H: historychats,
			}
			conn.WriteJSON(His)

		}

		tclient := Send{
			Conn:    conn,
			Message: make(chan Chat, 20),
		}

		mu.Lock()

		clients[&tclient] = true
		mu.Unlock()
		go send(conn, tclient.Message)
		messages <- login
		defer func() {

			mu.Lock()
			delete(clients, &tclient)
			mu.Unlock()
			close(tclient.Message)
			messages <- Chat{
				Type1:   "out",
				Name:    login.Name,
				Content: login.Name + "已经退出",
			}

		}()
		for {
			var message Chat
			err = conn.ReadJSON(&message)
			if err != nil {
				return
			}
			messages <- message
		}

	})

	return r

}
