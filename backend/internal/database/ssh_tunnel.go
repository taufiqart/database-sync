package database

import (
	"fmt"
	"io"
	"net"
	"time"

	"golang.org/x/crypto/ssh"
)

// SSHTunnel represents a port forwarding SSH tunnel.
type SSHTunnel struct {
	client    *ssh.Client
	localAddr string
	listener  net.Listener
	closed    chan struct{}
}

// NewSSHTunnel establishes an SSH tunnel to forward a local port to a remote database port.
func NewSSHTunnel(sshHost string, sshPort int, sshUser, sshPassword, sshKey, dbHost string, dbPort int) (*SSHTunnel, string, error) {
	var authMethods []ssh.AuthMethod
	if sshKey != "" {
		signer, err := ssh.ParsePrivateKey([]byte(sshKey))
		if err != nil {
			return nil, "", fmt.Errorf("parse private key: %w", err)
		}
		authMethods = append(authMethods, ssh.PublicKeys(signer))
	} else if sshPassword != "" {
		authMethods = append(authMethods, ssh.Password(sshPassword))
	} else {
		return nil, "", fmt.Errorf("no ssh authentication provided")
	}

	config := &ssh.ClientConfig{
		User:            sshUser,
		Auth:            authMethods,
		HostKeyCallback: ssh.InsecureIgnoreHostKey(),
		Timeout:         15 * time.Second,
	}

	addr := fmt.Sprintf("%s:%d", sshHost, sshPort)
	client, err := ssh.Dial("tcp", addr, config)
	if err != nil {
		return nil, "", fmt.Errorf("ssh dial: %w", err)
	}

	// Listen on an available random local port
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		client.Close()
		return nil, "", fmt.Errorf("local listen: %w", err)
	}

	tunnel := &SSHTunnel{
		client:    client,
		localAddr: listener.Addr().String(),
		listener:  listener,
		closed:    make(chan struct{}),
	}

	go tunnel.run(fmt.Sprintf("%s:%d", dbHost, dbPort))

	return tunnel, tunnel.localAddr, nil
}

func (t *SSHTunnel) run(remoteAddr string) {
	for {
		localConn, err := t.listener.Accept()
		if err != nil {
			select {
			case <-t.closed:
				return
			default:
				continue
			}
		}
		go t.forward(localConn, remoteAddr)
	}
}

func (t *SSHTunnel) forward(localConn net.Conn, remoteAddr string) {
	defer localConn.Close()

	remoteConn, err := t.client.Dial("tcp", remoteAddr)
	if err != nil {
		return
	}
	defer remoteConn.Close()

	done := make(chan struct{}, 2)

	go func() {
		io.Copy(remoteConn, localConn)
		done <- struct{}{}
	}()

	go func() {
		io.Copy(localConn, remoteConn)
		done <- struct{}{}
	}()

	<-done
}

// Close terminates the listener and the SSH connection.
func (t *SSHTunnel) Close() error {
	close(t.closed)
	err1 := t.listener.Close()
	err2 := t.client.Close()
	if err1 != nil {
		return err1
	}
	return err2
}
