package external

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/exec"
	"strings"

	"github.com/govnet-pdpo/pdpo-core-api/config"
	"go.uber.org/zap"
)

type WsSecurity struct {
	Username       string
	Nonce          string
	Created        string
	PasswordDigest string
}

type VerifyNinRequest struct {
	NIN         string
	Surname     string
	GivenNames  string
	DocumentID  string
	DateOfBirth string
}

type VerifyNinResponse struct {
	Success           bool
	NationalID        string `xml:"nationalId"`
	DocumentID        string `xml:"documentId"`
	Surname           string `xml:"surname"`
	GivenNames        string `xml:"givenNames"`
	OtherNames        string `xml:"otherNames"`
	DateOfBirth       string `xml:"dateOfBirth"`
	MatchingStatus    string `xml:"matchingStatus"`
	CardStatus        string `xml:"cardStatus"`
	TransactionStatus string `xml:"transactionStatus"`
	PasswordDaysLeft  string `xml:"passwordDaysLeft"`
	ExecutionCost     string `xml:"executionCost"`
	Message           string
	Error             string
}

type NINResponse struct {
	XMLName xml.Name `xml:"Envelope"`
	Text    string   `xml:",chardata"`
	Soap    string   `xml:"soap,attr"`
	Body    struct {
		Text                            string `xml:",chardata"`
		VerifyPersonInformationResponse struct {
			Text   string `xml:",chardata"`
			Ns2    string `xml:"ns2,attr"`
			Return struct {
				Text              string `xml:",chardata"`
				TransactionStatus struct {
					Text              string `xml:",chardata"`
					TransactionStatus string `xml:"transactionStatus"`
					PasswordDaysLeft  string `xml:"passwordDaysLeft"`
					ExecutionCost     string `xml:"executionCost"`
					Error             struct {
						Text    string `xml:",chardata"`
						Message string `xml:"message"`
					} `xml:"error"`
				} `xml:"transactionStatus"`
				MatchingStatus string `xml:"matchingStatus"`
				CardStatus     string `xml:"cardStatus"`
			} `xml:"return"`
		} `xml:"verifyPersonInformationResponse"`
	} `xml:"Body"`
	Success bool
}

type NiraService struct {
	Endpoint string
	Username string
	Password string
	config   *config.Config
	logger   *zap.Logger
}

func NewNiraService(config *config.Config, logger *zap.Logger) *NiraService {
	return &NiraService{
		Endpoint: config.ExternalServices.NiraConfig.BaseURL,
		Username: config.ExternalServices.NiraConfig.Username,
		Password: config.ExternalServices.NiraConfig.Password,
		config:   config,
		logger:   logger,
	}
}

func (s *NiraService) generateWsSecurity(username, password string) (*WsSecurity, error) {
	pwd, _ := os.Getwd()
	cmd := exec.Command("java", "-jar", pwd+"app.jar", fmt.Sprintf(`%s`, username), password)
	log.Print(cmd.String())
	stdout, err := cmd.Output()
	if err != nil {
		return nil, err
	}
	std := strings.TrimSuffix(string(stdout), "\n")
	std = strings.ReplaceAll(std, `"`, "")
	resp := strings.Split(std, " ")
	return &WsSecurity{
		Username:       username,
		Nonce:          resp[1],
		Created:        resp[2],
		PasswordDigest: resp[3],
	}, nil
}

func (s *NiraService) VerifyNIN(req VerifyNinRequest) (*NINResponse, error) {
	var sec *WsSecurity
	var err error
	sec, err = s.generateWsSecurity(s.Username, s.Password)
	if err != nil {
		return nil, fmt.Errorf("failed to generate WS-Security: %v", err)
	}
	log.Print(sec)
	soap := fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
                  xmlns:fac="http://facade.server.pilatus.thirdparty.tidis.muehlbauer.de/"
                  xmlns:wsse="http://docs.oasis-open.org/wss/2004/01/oasis-200401-wss-wssecurity-secext-1.0.xsd">
  <soapenv:Header>
    <wsse:UsernameToken>
      <wsse:Username>%s</wsse:Username>
      <wsse:Password Type="PasswordDigest">%s</wsse:Password>
      <wsse:Nonce>%s</wsse:Nonce>
      <wsse:Created>%s</wsse:Created>
    </wsse:UsernameToken>
  </soapenv:Header>
  <soapenv:Body>
    <fac:verifyPersonInformation>
      <request>
        <nationalId>%s</nationalId>
        <surname>%s</surname>
        <otherNames></otherNames>
        <documentId>%s</documentId>
        <dateOfBirth>%s</dateOfBirth>
        <givenNames>%s</givenNames>
      </request>
    </fac:verifyPersonInformation>
  </soapenv:Body>
</soapenv:Envelope>`, sec.Username, sec.PasswordDigest, sec.Nonce, sec.Created, req.NIN, req.Surname, req.DocumentID, req.DateOfBirth, req.GivenNames)

	log.Print(soap)

	client := &http.Client{}
	httpReq, err := http.NewRequest("POST", s.Endpoint, bytes.NewBuffer([]byte(soap)))
	if err != nil {
		return nil, err
	}
	s.logger.Info("NIRA Request", zap.Any("Request", string([]byte(soap))))

	httpReq.Header.Set("Content-Type", "text/xml;charset=UTF-8")
	httpReq.Header.Set("SOAPAction", "")

	resp, err := client.Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	bodyBytes, _ := io.ReadAll(resp.Body)
	bodyStr := string(bodyBytes)

	s.logger.Info("NIRA Response", zap.Any("Response", bodyStr))
	var result NINResponse
	result.Success = true
	if err := xml.Unmarshal(bodyBytes, &result); err != nil {
		log.Println("Failed to parse return:", err)
		result.Success = false
		return nil, fmt.Errorf("%s", err.Error())
	}
	if resp.StatusCode != http.StatusOK {
		result.Success = false
		return nil, fmt.Errorf("%s", result.Body.VerifyPersonInformationResponse.Return.TransactionStatus.Error.Message)
	}
	return &result, nil
}
