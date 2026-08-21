package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"math/rand"
	"net"
	"os"
	"strings"
	"time"
)

// 12 Byte header - 6 fields each of 16 bits (2 bytes)
type DNSheader struct {
	ID uint16 // 16 bits
	Flags uint16
	QDCount uint16
	ANCount uint16
	NSCount uint16
	ARCount uint16
}

func main(){
	args := os.Args
	if len(args) != 2 {
		fmt.Println("Usage: ./resolver <domain name to resolve>")
		return
	}

	domainName := args[1]

	header := &DNSheader{
		ID: uint16(rand.Uint32()), // random 16 bit integer
		Flags: 0x0100, // translates to - standard query, recursion required
		QDCount: 1, // we're asking exactly 1 question
		ANCount: 0, // 0 answer (this is a query)
		ARCount: 0,
		NSCount: 0,
	}


	var buf bytes.Buffer
	err := binary.Write(&buf, binary.BigEndian, header)
	if err != nil {
		fmt.Println("Error initialising header")
		return
	}

	// add the encoded domain name to our buf
	err = binary.Write(&buf, binary.BigEndian, EncodeDomainName(domainName))
	if err != nil {
		fmt.Println("error adding QNAME to header")
		return
	}

	// right after the domain name, add the QTYPE and QCLASS 
	QTYPE := uint16(1)
	QCLASS := uint16(1)

	binary.Write(&buf, binary.BigEndian, QTYPE)
	binary.Write(&buf, binary.BigEndian, QCLASS)

	// request 
	fmt.Println("Hex Request: ")
	fmt.Printf("%x\n\n", buf.Bytes())

	// send the request
	FireUDP(&buf)
}

// domain name is split by '.'
// each word is pre pended by it's size
// last zero length byte 0x00
func EncodeDomainName(domain string) []byte {
	parts := strings.Split(domain, ".")

	var buf []byte

	for _, word := range parts {
		buf = append(buf, byte(len(word)))		
		// then append the actual chars 
		for _, char := range word {
			buf = append(buf, byte(char))
		}
	}

	// append the 0 length byte to end the QNAME sequence 
	buf = append(buf, byte(0x00))

	return buf
}

func FireUDP(buf *bytes.Buffer){
	// hit the public cloudflare resolver at port 53 (DNS query port)
	addr, err := net.ResolveUDPAddr("udp", "1.1.1.1:53")
	if err != nil {
		fmt.Println("Error resolving Cloudflare", err)
		return
	}

	// nil for local addr so OS automatically picks open port
	conn, err := net.DialUDP("udp", nil,  addr)
	if err != nil {
		fmt.Println("Error connecting")
		return
	}
	defer conn.Close()


	// write our request directly to the UDP connection
	reqSize, err := conn.Write(buf.Bytes())
	if err != nil {
		fmt.Println("Error sending request")
		return
	}

	fmt.Printf("%d sized request sent\n", reqSize)

	// set deadline so socket will forcefully hang after 5 seconds
	conn.SetDeadline(time.Now().Add(5 * time.Second))

	// response will be of max 512 bytes (historically)
	resp := make([]byte, 512)

	respSize, err := conn.Read(resp)
	if err != nil {
		fmt.Println("Error receiving response")
	}

	fmt.Printf("%d sized response received: \n", respSize)
	fmt.Printf("%x\n\n", resp[:respSize])



	DeserialiseResponse(resp[:respSize], reqSize)
}

func DeserialiseResponse(resp []byte, reqSize int){
	// first check how many answers server sent 
	// ANCount is byte 6 & 7
	ansCount := binary.BigEndian.Uint16(resp[6:8])
	if ansCount == 0 {
		println("No Ip found") 
		return
	}
	
	// answer begins fromt he next byte of the request size 
	// but zero indexed so next byte is exactly this
	ansCursor := reqSize 

	for range ansCount {
		// skip the Name Pointer (domain name is a pointer not completely repeated) 2 bytes 
		// Type (2 bytes), Class (2 bytes), TTL (4 bytes) - total 10 byte leap 
		ansCursor += 10

		// next 2 bytes will give u data length 
		RDLength := binary.BigEndian.Uint16(resp[ansCursor : ansCursor + 2])
		ansCursor += 2
		if RDLength == 4 {
			b1 := resp[ansCursor]
			ansCursor++;

			b2 := resp[ansCursor]
			ansCursor++;

			b3 := resp[ansCursor]
			ansCursor++;

			b4 := resp[ansCursor]
			ansCursor++;

			// the final 4 bytes are the IP address
			fmt.Println("IP Resolved:")
			fmt.Printf("%d.%d.%d.%d", b1, b2, b3, b4)
		} else {
			// skip this data if this is not standard ipv4 address (ex CNAME)
			ansCursor += int(RDLength)
		}
	}
}
