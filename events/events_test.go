package events

import (
	"testing"
	"time"
)

func TestShutdownChannel(t *testing.T) {
	ch := ChanelShutdownServerHTTP()
	if ch == nil || *ch == nil {
		t.Fatal("канал завершения HTTP не создан")
	}
	done := make(chan struct{})
	go func() {
		<-*ch
		close(done)
	}()
	ShutdownServerHTTP()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("ShutdownServerHTTP не отправил сигнал")
	}
}

func TestChanelShutdownServerHTTPReturnsSameChannel(t *testing.T) {
	if ChanelShutdownServerHTTP() != ChanelShutdownServerHTTP() {
		t.Fatal("должен возвращаться один и тот же канал")
	}
}
