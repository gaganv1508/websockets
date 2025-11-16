package api

import (
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"time"

	"github.com/gorilla/websocket"
	"github.com/labstack/echo/v4"
)

type Server struct {
	echo    *echo.Echo
	connMap map[string]*websocket.Conn
}

func NewServer() *Server {
	return &Server{
		echo:    echo.New(),
		connMap: make(map[string]*websocket.Conn),
	}
}

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

func (e *Server) PostData() echo.HandlerFunc {
	return func(c echo.Context) error {
		//c.Request().Header.Set("Connection", "Upgrade")
		conn, err := upgrader.Upgrade(c.Response(), c.Request(), nil)
		if err != nil {
			slog.Error("error in upgrading websocket connection", err.Error(), err)
			return c.JSON(echo.ErrBadRequest.Code, err)
		}

		_, message, err := conn.ReadMessage()
		if err != nil {
			slog.Error("error in reading message", err.Error(), err)
			return c.JSON(echo.ErrBadRequest.Code, err)
		}
		e.connMap["Web1"] = conn
		if err = conn.WriteJSON(`{
		Hey Boy}`); err != nil {
			slog.Error("error in writing message", err.Error(), err)
			return c.JSON(echo.ErrBadRequest.Code, err)
		}
		fmt.Println("Message ", string(message))
		return nil

	}
}
func (e *Server) ProcessData() {

	ticker := time.NewTicker(3 * time.Second)
	defer ticker.Stop()
	for t := range ticker.C {
		fmt.Println("Tick at", t)
		for key, conn := range e.connMap {
			fmt.Println("Websocket running ", key)
			if err := conn.WriteJSON(`{Hello}`); err != nil {
				slog.Error("error in sending message", err.Error(), err)
			}
		}
	}
}
func (e *Server) Start() {
	go e.ProcessData()
	e.echo.GET("/ws", e.PostData())
	if err := e.echo.Start(":8080"); err != nil {
		log.Fatalf("error in starting server %s", err.Error())
	}

}
