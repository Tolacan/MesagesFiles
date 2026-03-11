package responses

import "encoding/xml"

type TwiMLMessageResponse struct {
	XMLName xml.Name      `xml:"Response"`
	Message *TwiMLMessage `xml:"Message,omitempty"`
}

type TwiMLMessage struct {
	Body string `xml:",chardata"`
}

func NewTwiMLMessageResponse(message string) TwiMLMessageResponse {
	if message == "" {
		return TwiMLMessageResponse{}
	}

	return TwiMLMessageResponse{
		Message: &TwiMLMessage{Body: message},
	}
}

func (r TwiMLMessageResponse) XML() ([]byte, error) {
	payload, err := xml.Marshal(r)
	if err != nil {
		return nil, err
	}

	return append([]byte(xml.Header), payload...), nil
}
