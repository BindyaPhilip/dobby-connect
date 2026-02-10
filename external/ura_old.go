package external

import (
	"bytes"
	"context"
	"encoding/xml"
	"fmt"
	"log"
	"net/http"

	"github.com/govnet-pdpo/pdpo-core-api/config"
	"github.com/govnet-pdpo/pdpo-core-api/pkg/httpClient"
	"go.uber.org/zap"
)

type URA interface {
	GetPRN(ctx context.Context, request PrnRequest) (*GetPRNResponse, error)
	GetPRNStatus(ctx context.Context, prn string) (*PRNResponse, error)
	GetTINDetails(ctx context.Context, tin string) (*TINResponse, error)
}

type uraClient struct {
	config *config.Config
	logger *zap.Logger
}

func NewURAOldClient(config *config.Config, logger *zap.Logger) URA {
	return &uraClient{
		config: config,
		logger: logger,
	}
}

type GetPRNResponse struct {
	XMLName xml.Name `xml:"Envelope"`
	Text    string   `xml:",chardata"`
	S       string   `xml:"s,attr"`
	Body    struct {
		Text           string `xml:",chardata"`
		GetPRNResponse struct {
			Text         string `xml:",chardata"`
			Xmlns        string `xml:"xmlns,attr"`
			GetPRNResult struct {
				Text       string `xml:",chardata"`
				A          string `xml:"a,attr"`
				I          string `xml:"i,attr"`
				ErrorCode  string `xml:"ErrorCode"`
				ErrorDesc  string `xml:"ErrorDesc"`
				ExpiryDate string `xml:"ExpiryDate"`
				PRN        string `xml:"PRN"`
				SearchCode string `xml:"SearchCode"`
			} `xml:"GetPRNResult"`
		} `xml:"GetPRNResponse"`
	} `xml:"Body"`
}

type PRNResponse struct {
	XMLName xml.Name `xml:"Envelope"`
	Text    string   `xml:",chardata"`
	S       string   `xml:"s,attr"`
	Body    struct {
		Text                   string `xml:",chardata"`
		CheckPRNStatusResponse struct {
			Text                 string `xml:",chardata"`
			Xmlns                string `xml:"xmlns,attr"`
			CheckPRNStatusResult struct {
				Text       string `xml:",chardata"`
				A          string `xml:"a,attr"`
				I          string `xml:"i,attr"`
				AmountPaid string `xml:"AmountPaid"`
				CountyName string `xml:"CountyName"`
				Currency   struct {
					Text string `xml:",chardata"`
					Nil  string `xml:"nil,attr"`
				} `xml:"Currency"`
				DatePaid struct {
					Text string `xml:",chardata"`
					Nil  string `xml:"nil,attr"`
				} `xml:"DatePaid"`
				DistrictName   string `xml:"DistrictName"`
				ErrorCode      string `xml:"ErrorCode"`
				ErrorDesc      string `xml:"ErrorDesc"`
				FeesPerUnit    string `xml:"FeesPerUnit"`
				InstrumentID   string `xml:"InstrumentID"`
				LandlineNumber struct {
					Text string `xml:",chardata"`
					Nil  string `xml:"nil,attr"`
				} `xml:"LandlineNumber"`
				MDAName string `xml:"MDAName"`
				MaxUnit struct {
					Text string `xml:",chardata"`
					Nil  string `xml:"nil,attr"`
				} `xml:"MaxUnit"`
				MinUnit      string `xml:"MinUnit"`
				MobileNumber string `xml:"MobileNumber"`
				NoOfUnits    string `xml:"NoOfUnits"`
				PRN          string `xml:"PRN"`
				PaymentBank  struct {
					Text string `xml:",chardata"`
					Nil  string `xml:"nil,attr"`
				} `xml:"PaymentBank"`
				PaymentExpiryDate string `xml:"PaymentExpiryDate"`
				PaymentMode       struct {
					Text string `xml:",chardata"`
					Nil  string `xml:"nil,attr"`
				} `xml:"PaymentMode"`
				RealizationDate struct {
					Text string `xml:",chardata"`
					Nil  string `xml:"nil,attr"`
				} `xml:"RealizationDate"`
				ReferenceNumber string `xml:"ReferenceNumber"`
				SearchCode      string `xml:"SearchCode"`
				StationName     string `xml:"StationName"`
				StatusCode      string `xml:"StatusCode"`
				StatusDesc      string `xml:"StatusDesc"`
				SubcountyName   struct {
					Text string `xml:",chardata"`
					Nil  string `xml:"nil,attr"`
				} `xml:"SubcountyName"`
				TIN struct {
					Text string `xml:",chardata"`
					Nil  string `xml:"nil,attr"`
				} `xml:"TIN"`
				TaxHeadCode   string `xml:"TaxHeadCode"`
				TaxHeadName   string `xml:"TaxHeadName"`
				TaxPayerEmail struct {
					Text string `xml:",chardata"`
					Nil  string `xml:"nil,attr"`
				} `xml:"TaxPayerEmail"`
				TaxPayerName string `xml:"TaxPayerName"`
				VillageName  struct {
					Text string `xml:",chardata"`
					Nil  string `xml:"nil,attr"`
				} `xml:"VillageName"`
			} `xml:"CheckPRNStatusResult"`
		} `xml:"CheckPRNStatusResponse"`
	} `xml:"Body"`
}

type TINResponse struct {
	XMLName xml.Name `xml:"Envelope"`
	Text    string   `xml:",chardata"`
	S       string   `xml:"s,attr"`
	Body    struct {
		Text                          string `xml:",chardata"`
		GetClientRegistrationResponse struct {
			Text                        string `xml:",chardata"`
			Xmlns                       string `xml:"xmlns,attr"`
			GetClientRegistrationResult struct {
				Text           string `xml:",chardata"`
				A              string `xml:"a,attr"`
				I              string `xml:"i,attr"`
				ContactNumber  string `xml:"ContactNumber"`
				County         string `xml:"County"`
				District       string `xml:"District"`
				ErrorCode      string `xml:"ErrorCode"`
				ErrorDesc      string `xml:"ErrorDesc"`
				IsCustomsAgent string `xml:"IsCustomsAgent"`
				IsLicenseValid struct {
					Text string `xml:",chardata"`
					Nil  string `xml:"nil,attr"`
				} `xml:"IsLicenseValid"`
				LicenseNumber struct {
					Text string `xml:",chardata"`
					Nil  string `xml:"nil,attr"`
				} `xml:"LicenseNumber"`
				MobileNumber       string `xml:"MobileNumber"`
				PostalAddress      string `xml:"PostalAddress"`
				RegistrationStatus string `xml:"RegistrationStatus"`
				SubCounty          string `xml:"SubCounty"`
				TIN                string `xml:"TIN"`
				TaxPayerEmail      string `xml:"TaxPayerEmail"`
				TaxPayerName       string `xml:"TaxPayerName"`
				TelephoneNumber    string `xml:"TelephoneNumber"`
				TypeofUser         string `xml:"TypeofUser"`
				Village            string `xml:"Village"`
			} `xml:"GetClientRegistrationResult"`
		} `xml:"GetClientRegistrationResponse"`
	} `xml:"Body"`
}

// GetPRN generates a new prn from URA.
func (u *uraClient) GetPRN(ctx context.Context, request PrnRequest) (*GetPRNResponse, error) {
	//	crypto := crypto.Crypto{}
	//	encryptedCredentials, err := crypto.Encrypt(fmt.Sprintf("%s%s", u.config.URAUsername, u.config.URAPassword), u.config.URACertificate)
	//	if err != nil {
	//		return nil, fmt.Errorf("error encrypting credentials %v", err)
	//	}
	//	signedCredentials, err := crypto.SignData(encryptedCredentials, u.config.URAMDACertificate)
	//	if err != nil {
	//		return nil, fmt.Errorf("error signing encrypted credentials %v", err)
	//	}
	bt := []byte(fmt.Sprintf(`
  <soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:tem="http://tempuri.org/" xmlns:urap="http://schemas.datacontract.org/2004/07/URAPaymentGateway.DataContracts">
   <soapenv:Header/>
   <soapenv:Body>
      <tem:GetPRN>
         <tem:PRNRequest>
            <urap:Amount>%s</urap:Amount>
            <urap:MobileNo>%s</urap:MobileNo>
            <urap:PaymentBankCode>%s</urap:PaymentBankCode>
            <urap:PaymentMode>%s</urap:PaymentMode>
            <urap:PaymentType>%s</urap:PaymentType>
            <urap:ReferenceNo>%s</urap:ReferenceNo>
            <urap:SRCSystem>%s</urap:SRCSystem>
            <urap:TaxHead>%s</urap:TaxHead>
            <urap:TaxPayerBankCode>%s</urap:TaxPayerBankCode>
            <urap:TaxPayerName>%s</urap:TaxPayerName>
         </tem:PRNRequest>
         <tem:concatenatedUsernamePasswordSignature>%s</tem:concatenatedUsernamePasswordSignature>
         <tem:encryptedConcatenatedUsernamePassword>%s</tem:encryptedConcatenatedUsernamePassword>
         <tem:userName>%s</tem:userName>
      </tem:GetPRN>
   </soapenv:Body>
</soapenv:Envelope>
    `, request.Amount, request.MobileNo, "HFB", request.PaymentMode, request.PaymentType,
		request.ReferenceNo, "ETAX", u.config.ExternalServices.URAOldConfig.TaxHead, "HFB", request.TaxPayerName, u.config.ExternalServices.URAOldConfig.Signature, u.config.ExternalServices.URAOldConfig.Password, u.config.ExternalServices.URAOldConfig.Username))

	client := httpClient.NewHTTPClient(u.logger, "URA")
	var headers []map[string]string
	headers = append(headers, map[string]string{
		"Content-Type": "text/xml",
		"SOAPAction":   "http://tempuri.org/IPaymentService/GetPRN",
	})
	response, err := client.SendRequest(http.MethodPost, headers, u.config.ExternalServices.URAOldConfig.BaseURL, bytes.NewBuffer(bt))
	if err != nil {
		return nil, err
	}
	var resp GetPRNResponse
	if err := xml.Unmarshal(response, &resp); err != nil {
		log.Print("error reading response", err.Error())
		return nil, err
	}
	return &resp, nil
}

// GetPRNStatus generates a new prn from URA.
func (u *uraClient) GetPRNStatus(ctx context.Context, prn string) (*PRNResponse, error) {
	//	crypto := crypto.Crypto{}
	//	encryptedCredentials, err := crypto.Encrypt(fmt.Sprintf("%s%s", u.config.URAUsername, u.config.URAPassword), u.config.URACertificate)
	//	if err != nil {
	//		return nil, fmt.Errorf("error encrypting credentials %v", err)
	//	}
	//	signedCredentials, err := crypto.SignData(encryptedCredentials, u.config.URAMDACertificate)
	//	if err != nil {
	//		return nil, fmt.Errorf("error signing encrypted credentials %v", err)
	//	}
	bt := []byte(fmt.Sprintf(`
  <soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:tem="http://tempuri.org/" xmlns:urap="http://schemas.datacontract.org/2004/07/URAPaymentGateway.DataContracts">
   <soapenv:Header/>
   <soapenv:Body>
      <tem:CheckPRNStatus>
          <tem:strPRN>%s</tem:strPRN>
         <tem:concatenatedUsernamePasswordSignature>%s</tem:concatenatedUsernamePasswordSignature>
         <tem:encryptedConcatenatedUsernamePassword>%s</tem:encryptedConcatenatedUsernamePassword>
         <tem:userName>%s</tem:userName>
      </tem:CheckPRNStatus>
   </soapenv:Body>
</soapenv:Envelope>
    `, prn, u.config.ExternalServices.URAOldConfig.Signature, u.config.ExternalServices.URAOldConfig.Password, u.config.ExternalServices.URAOldConfig.Username))
	client := httpClient.NewHTTPClient(u.logger, "URA")
	var headers []map[string]string
	headers = append(headers, map[string]string{
		"Content-Type": "text/xml",
		"SOAPAction":   "http://tempuri.org/IPaymentService/CheckPRNStatus",
	})
	response, err := client.SendRequest(http.MethodPost, headers, u.config.ExternalServices.URAOldConfig.BaseURL, bytes.NewBuffer(bt))
	if err != nil {
		return nil, err
	}
	var resp PRNResponse
	if err := xml.Unmarshal(response, &resp); err != nil {
		log.Print("error reading response", err.Error())
		return nil, err
	}
	return &resp, nil
}

// GetPRNStatus generates a new prn from URA.
func (u *uraClient) GetTINDetails(ctx context.Context, tin string) (*TINResponse, error) {
	//	crypto := crypto.Crypto{}
	//	encryptedCredentials, err := crypto.Encrypt(fmt.Sprintf("%s%s", u.config.URAUsername, u.config.URAPassword), u.config.URACertificate)
	//	if err != nil {
	//		return nil, fmt.Errorf("error encrypting credentials %v", err)
	//	}
	//	signedCredentials, err := crypto.SignData(encryptedCredentials, u.config.URAMDACertificate)
	//	if err != nil {
	//		return nil, fmt.Errorf("error signing encrypted credentials %v", err)
	//	}
	bt := []byte(fmt.Sprintf(`
    <soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:tem="http://tempuri.org/" xmlns:urap="http://schemas.datacontract.org/2004/07/URAPaymentGateway.DataContracts">
<soapenv:Header/>
<soapenv:Body>
     <tem:GetClientRegistration>
        <tem:TIN>%s</tem:TIN>            
        <tem:concatenatedUsernamePasswordSignature>%s</tem:concatenatedUsernamePasswordSignature>
        <tem:encryptedConcatenatedUsernamePassword>%s</tem:encryptedConcatenatedUsernamePassword>
        <tem:userName>%s</tem:userName>
    </tem:GetClientRegistration>
</soapenv:Body>
</soapenv:Envelope>
    `, tin, u.config.ExternalServices.URAOldConfig.Signature, u.config.ExternalServices.URAOldConfig.Password, u.config.ExternalServices.URAOldConfig.Username))
	client := httpClient.NewHTTPClient(u.logger, "URA")
	var headers []map[string]string
	headers = append(headers, map[string]string{
		"Content-Type": "text/xml",
		"SOAPAction":   "http://tempuri.org/IPaymentService/GetClientRegistration",
	})
	response, err := client.SendRequest(http.MethodPost, headers, u.config.ExternalServices.URAOldConfig.BaseURL, bytes.NewBuffer(bt))
	if err != nil {
		return nil, err
	}
	var resp TINResponse
	if err := xml.Unmarshal(response, &resp); err != nil {
		log.Print("error reading response", err.Error())
		return nil, err
	}
	return &resp, nil
}
