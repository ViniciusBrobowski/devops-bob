package outbox

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"sync"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

// Exchange é onde o worker publica. Tipo "topic": cada canal cria a sua fila e
// a liga com a routing key que lhe interessa (ex.: "saldo_alterado").
const Exchange = "estoque"

// Rabbit publica no RabbitMQ com publisher confirms: Publicar só retorna nil
// depois que o broker confirmou que guardou a mensagem.
type Rabbit struct {
	url string

	mu      sync.Mutex
	conn    *amqp.Connection
	ch      *amqp.Channel
	retorno chan amqp.Return
}

func NovoRabbit(url string) (*Rabbit, error) {
	r := &Rabbit{url: url}
	if err := r.conectar(); err != nil {
		return nil, err
	}
	return r, nil
}

// conectar abre conexão e canal, declara a exchange e liga os confirms.
// Chamada de novo, de forma preguiçosa, se a conexão cair.
func (r *Rabbit) conectar() error {
	conn, err := amqp.Dial(r.url)
	if err != nil {
		return fmt.Errorf("conectar ao rabbitmq: %w", err)
	}
	ch, err := conn.Channel()
	if err != nil {
		conn.Close()
		return err
	}
	// durable = sobrevive a reinício do broker.
	if err := ch.ExchangeDeclare(Exchange, "topic", true, false, false, false, nil); err != nil {
		conn.Close()
		return err
	}
	if err := ch.Confirm(false); err != nil { // liga os publisher confirms
		conn.Close()
		return err
	}
	r.conn, r.ch = conn, ch
	r.retorno = ch.NotifyReturn(make(chan amqp.Return, 16))
	return nil
}

func (r *Rabbit) Publicar(ctx context.Context, m Mensagem) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.ch == nil || r.ch.IsClosed() {
		if err := r.conectar(); err != nil {
			return err
		}
	}

	ctx, cancelar := context.WithTimeout(ctx, 10*time.Second)
	defer cancelar()

	conf, err := r.ch.PublishWithDeferredConfirmWithContext(ctx, Exchange, m.Tipo,
		true,  // mandatory: se nenhuma fila receber, o broker DEVOLVE (não descarta em silêncio)
		false, // immediate: obsoleto
		amqp.Publishing{
			ContentType:  "application/json",
			DeliveryMode: amqp.Persistent, // grava em disco
			MessageId:    strconv.FormatInt(m.ID, 10),
			Type:         m.Tipo,
			Timestamp:    time.Now(),
			Body:         m.Payload,
		})
	if err != nil {
		return fmt.Errorf("publicar: %w", err)
	}
	ok, err := conf.WaitContext(ctx)
	if err != nil {
		return fmt.Errorf("aguardar confirmação: %w", err)
	}
	if !ok {
		return errors.New("o broker recusou a mensagem (nack)")
	}
	// O broker manda o "devolvida" ANTES do ack; se há algo aqui, ninguém recebeu.
	select {
	case ret := <-r.retorno:
		return fmt.Errorf("mensagem sem destino (%s %q)", ret.ReplyText, ret.RoutingKey)
	default:
	}
	return nil
}

func (r *Rabbit) Fechar() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.conn == nil {
		return nil
	}
	return r.conn.Close()
}
