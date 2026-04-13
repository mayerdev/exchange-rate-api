package natshandler

import (
	"encoding/json"
	"exchange-rate-api/internal/rates"
	"fmt"
	"strings"

	"github.com/nats-io/nats.go"
)

const queueGroup = "exchange-rate-api"

type Server struct {
	service *rates.Service
	subject string
}

func NewServer(service *rates.Service, subject string) *Server {
	return &Server{service: service, subject: subject}
}

type response struct {
	Base  string  `json:"base,omitempty"`
	Quote string  `json:"quote,omitempty"`
	Rate  float64 `json:"rate,omitempty"`
	Error string  `json:"error,omitempty"`
}

func (s *Server) Listen(nc *nats.Conn) error {
	pattern := fmt.Sprintf("%s.*.*", s.subject)
	_, err := nc.QueueSubscribe(pattern, queueGroup, func(msg *nats.Msg) {
		tokens := strings.Split(msg.Subject, ".")
		if len(tokens) < 2 {
			s.reply(msg, response{Error: "invalid subject format, expected: subject.BASE.QUOTE"})
			return
		}

		base := strings.ToUpper(tokens[len(tokens)-2])
		quote := strings.ToUpper(tokens[len(tokens)-1])

		rate, err := s.service.GetRate(base, quote)
		if err != nil {
			s.reply(msg, response{Error: err.Error()})
			return
		}

		s.reply(msg, response{Base: base, Quote: quote, Rate: rate})
	})
	return err
}

func (s *Server) reply(msg *nats.Msg, r response) {
	data, _ := json.Marshal(r)
	_ = msg.Respond(data)
}
