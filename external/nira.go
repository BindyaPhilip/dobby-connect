package external

import (
	"bytes"
	"crypto/sha1"
	"encoding/base64"
	"encoding/xml"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"time"

	"github.com/govnet-pdpo/pdpo-core-api/config"
	"go.uber.org/zap"
)

type NiraService interface {
	ValidateNIN(surname, givenNames, documentId, dateOfBirth, nationalId string) (*NINResponse, error)
}

type niraService struct {
	config *config.Config
	logger *zap.Logger
}

func NewNiraService(config *config.Config, logger *zap.Logger) NiraService {
	return &niraService{
		config: config,
		logger: logger,
	}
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
}

func (n *niraService) ValidateNIN(surname, givenNames, documentId, dateOfBirth, nationalId string) (*NINResponse, error) {
	nonce := generateRandomString(16)
	nonce = base64.StdEncoding.EncodeToString([]byte(nonce))
	loc, _ := time.LoadLocation("Africa/Kampala")
	now := time.Now().In(loc)
	timestamp := now.Format("2006-01-02T15:04:05.000Z07:00")
	passwordSig := generatePasswordDigest(nonce, timestamp, n.config.ExternalServices.NiraConfig.Password)
	bt := bytes.NewBuffer([]byte(fmt.Sprintf(`<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
   xmlns:fac="http://facade.server.pilatus.thirdparty.tidis.muehlbauer.de/"
   xmlns:wsse= "http://docs.oasis-open.org/wss/2004/01/oasis-200401-wss-wssecurity-secext-1.0.xsd">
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
          <dateOfBirth>%s</dateOfBirth>
          <documentId>%s</documentId>
          <givenNames>%s</givenNames>
          <nationalId>%s</nationalId>
          <otherNames></otherNames>
          <surname>%s</surname>
        </request>
       </fac:verifyPersonInformation>
    </soapenv:Body>
   </soapenv:Envelope>
`, n.config.ExternalServices.NiraConfig.Username, passwordSig, nonce, timestamp, dateOfBirth, documentId, givenNames, nationalId, surname)))
	request, err := http.NewRequest(http.MethodPost, n.config.ExternalServices.NiraConfig.BaseURL, bt)
	if err != nil {
		return nil, err
	}
	n.logger.Info("NIRA Request", zap.Any("Request", string(bt.Bytes())))
	request.Header.Add("Content-Type", "text/xml;charset=UTF-8")
	request.Header.Add("SOAPAction", "")
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return nil, err
	}
	if response.StatusCode != http.StatusOK {
		var ninResponse NINResponse
		bq, err := io.ReadAll(response.Body)
		if err != nil {
			return nil, err
		}
		n.logger.Info("NIRA Request", zap.Any("Response Error", string(bq)))
		if err := xml.Unmarshal(bq, &ninResponse); err != nil {
			return nil, err
		}
		return nil, fmt.Errorf("%s", ninResponse.Body.VerifyPersonInformationResponse.Return.TransactionStatus.TransactionStatus)
	}
	var ninResponse NINResponse
	bq, err := io.ReadAll(response.Body)
	if err != nil {
		return nil, err
	}
	n.logger.Info("NIRA Request", zap.Any("Response", string(bq)))
	if err := xml.Unmarshal(bq, &ninResponse); err != nil {
		return nil, err
	}
	return &ninResponse, nil
}

func generatePasswordDigest(nonce, created, password string) string {
	passwordSha1 := sha1.Sum([]byte(password))
	combined := []byte(fmt.Sprintf("%s%s%s", nonce, created, passwordSha1))
	digest := sha1.Sum(combined)
	return base64.StdEncoding.EncodeToString(digest[:])
}

const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

func generateRandomString(length int) string {
	// Seed the random number generator
	rand.Seed(time.Now().UnixNano())

	b := make([]byte, length)
	for i := range b {
		b[i] = charset[rand.Intn(len(charset))]
	}
	return string(b)
}
