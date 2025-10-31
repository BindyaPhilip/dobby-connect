package auth

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"io"
	gohttp "net/http"
	"strings"
	"time"

	"github.com/go-kit/kit/auth/jwt"
	"github.com/go-kit/kit/endpoint"
	"github.com/google/uuid"
	errorz "github.com/govnet-pdpo/pdpo-core-api/pkg/errors"
	"github.com/kod2ulz/gostart/api"
	"github.com/kod2ulz/gostart/collections"
	"github.com/kod2ulz/gostart/http"
	"github.com/kod2ulz/gostart/logr"
	"github.com/kod2ulz/gostart/storage"
	"github.com/kod2ulz/gostart/utils"
	"github.com/o1egl/paseto"
	"github.com/pkg/errors"
)

var (
	env                = utils.Env.Helper("AUTH_CLIENT")
	KeyRefreshInterval = env.Get("KEY_REFRESH_INTERVAL", "3h").Duration()
	TOKEN_ISSUER       = env.Get("TOKEN_ISSUER", "").String()
	CLIENT_ID          = env.Get("ID", "").String()
	CONFIG_ROOT        = env.Get("CONFIG_ROOT", "api/.wellknown/config").String()
)

// todo:
// token verification -> claims
// client verification (todo::)
// fetch config (realms and so on)
// MFA client finalisation

type RealmKey struct {
	public ed25519.PublicKey
	realm  string
}

func (k RealmKey) PublicPEM() []byte {
	if data, err := x509.MarshalPKIXPublicKey(k.public); err == nil {
		return pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: data})
	}
	return []byte{}
}

// create a json unmarshaller for realmkey
func (k RealmKey) MarshalJSON() (out []byte, err error) {
	return json.Marshal(map[string]any{
		"realm": k.realm, "publicKey": map[string]any{"key": k.public, "pem": string(k.PublicPEM())},
	})
}

func (k *RealmKey) SetData(data Data) (err error) {
	var key []byte
	if realm, ok := data["realm"]; !ok {
		return errors.Errorf("realm missing in payload")
	} else if k.realm, ok = realm.(string); !ok {
		return errors.Errorf("realm cannot be assigned from %T", realm)
	} else if publicObj, ok := data["publicKey"]; !ok {
		return errors.Errorf("public key definition missing in payload")
	} else if publicData, ok := publicObj.(map[string]any); !ok {
		return errors.Errorf("unexpected %T format for public key", publicData)
	} else if keyData, ok := publicData["key"]; !ok {
		return errors.Errorf("key field missing in payload")
	} else if key, err = base64.StdEncoding.DecodeString(keyData.(string)); err != nil {
		return errors.Wrapf(err, "error decoding key from base64 string")
	}
	k.public = key
	return nil
}

func (k RealmKey) Key() string { return k.realm }

type Initializer func(*httpClient)

func WithHost(host string) Initializer {
	return func(hc *httpClient) { hc.host = host }
}

func WithIssuer(issuer string) Initializer {
	return func(hc *httpClient) {
		hc.issuer = issuer
		hc.validators.Add(WithClaimIssuer(issuer))
	}
}

func WithClientID(clientId string) Initializer {
	return func(hc *httpClient) {
		hc.clientId = clientId
		hc.validators.Add(WithClaimClientID(clientId))
	}
}

func Http(log *logr.Logger, opts ...Initializer) (out *httpClient) {
	if log == nil {
		logr.Config()
		log = logr.Log()
	}
	out = &httpClient{
		log: log, tokener: paseto.NewV2(), validators: []ClaimValidator{},
		base: CONFIG_ROOT, issuer: TOKEN_ISSUER, clientId: CLIENT_ID}
	for _, opt := range opts {
		opt(out)
	}
	if out.host == "" {
		if out.host = env.Get("HOST").String(); out.host == "" {
			SERVICE_NAME := env.Get("SERVICE_NAME", "auth").String()
			SERVICE_HOST := env.Get("SERVICE_HOST", SERVICE_NAME).String()
			SERVICE_PORT := env.Get("SERVICE_PORT", "80").Int()
			defaultUrl := utils.Net.Http(SERVICE_HOST, SERVICE_PORT)
			out.host = env.Get("CLIENT_HOST", defaultUrl).String()
		}
	}
	if !strings.HasPrefix(out.host, "http") {
		out.host = "http://" + out.host
	}
	out.preStartupValidate()
	out.keys = storage.NewMemoryCache(log,
		storage.WithDefaultTTL[string, RealmKey, errorz.Error](KeyRefreshInterval),
		storage.WithFetcherFunc(out.fetchKeys),
	)
	return
}

type httpClient struct {
	host       string
	base       string
	issuer     string
	clientId   string
	tokener    *paseto.V2
	log        *logr.Logger
	keys       storage.Cache[string, RealmKey, errorz.Error]
	validators collections.List[ClaimValidator]
}

func (c *httpClient) preStartupValidate() {
	for k, v := range map[string]string{
		"host": c.host, //"issuer": out.issuer, "cliendId": out.clientId,
	} {
		if v == "" {
			c.log.Fatalf("%T: parameter %s is not initialised", c, k)
		}
	}
	return
}

func (c *httpClient) baseUrl(path ...string) (out string) {
	out = c.host + "/" + c.base
	if len(path) > 0 {
		out += "/" + strings.Trim(strings.Join(path, "/"), "/")
	}
	return strings.Trim(out, "/")
}

func (c *httpClient) hostUrl(path ...string) (out string) {
	out = c.host
	if len(path) > 0 {
		out += "/" + strings.Trim(strings.Join(path, "/"), "/")
	}
	return strings.Trim(out, "/")
}

type Data map[string]any

type RegisteredUser struct {
	Id             string      `json:"id"`
	Realm          string      `json:"realm"`
	AccountId      string      `json:"accountId"`
	PersonId       string      `json:"personId"`
	CountryId      string      `json:"countryId"`
	Name           interface{} `json:"name"`
	Username       string      `json:"username"`
	Phone          string      `json:"phone"`
	Avatar         interface{} `json:"avatar"`
	Timezone       interface{} `json:"timezone"`
	EmailVerified  bool        `json:"emailVerified"`
	PhoneVerified  bool        `json:"phoneVerified"`
	ActivatedAt    interface{} `json:"activatedAt"`
	KeySetAt       interface{} `json:"keySetAt"`
	BlockedAt      interface{} `json:"blockedAt"`
	BlockedUntil   interface{} `json:"blockedUntil"`
	BlockedMessage interface{} `json:"blockedMessage"`
	CreatedAt      time.Time   `json:"createdAt"`
	UpdatedAt      time.Time   `json:"updatedAt"`
	DisabledAt     interface{} `json:"disabledAt"`
	ArchivedAt     interface{} `json:"archivedAt"`
	Actions        []string    `json:"actions"`
	Email          string      `json:"email"`
	Profile        struct {
		Id         string      `json:"id"`
		UserId     string      `json:"userId"`
		Name       string      `json:"name"`
		Gender     interface{} `json:"gender"`
		Bio        interface{} `json:"bio"`
		AvatarUrl  interface{} `json:"avatarUrl"`
		VerifiedAt interface{} `json:"verifiedAt"`
		CreatedAt  time.Time   `json:"createdAt"`
		UpdatedAt  time.Time   `json:"updatedAt"`
		Person     struct {
			Id            string      `json:"id"`
			FirstName     string      `json:"firstName"`
			MiddleNames   interface{} `json:"middleNames"`
			Sex           string      `json:"sex"`
			LastName      string      `json:"lastName"`
			DateBorn      interface{} `json:"dateBorn"`
			DateDied      interface{} `json:"dateDied"`
			VerifiedAt    interface{} `json:"verifiedAt"`
			DisabledAt    interface{} `json:"disabledAt"`
			CreatedAt     time.Time   `json:"createdAt"`
			UpdatedAt     time.Time   `json:"updatedAt"`
			NationalityId string      `json:"nationalityId"`
		} `json:"person"`
	} `json:"profile"`
	Account struct {
		Id        string      `json:"id"`
		Name      string      `json:"name"`
		Entity    string      `json:"entity"`
		Realm     string      `json:"realm"`
		ParentId  interface{} `json:"parentId"`
		CountryId string      `json:"countryId"`
		PartyId   string      `json:"partyId"`
		Access    struct {
			Origin struct {
				Agent     string        `json:"agent"`
				Cidr      []string      `json:"cidr"`
				Countries []interface{} `json:"countries"`
			} `json:"origin"`
			Users struct {
				Domains        []interface{} `json:"domains"`
				PasswordPolicy struct {
					MinLength      int  `json:"minLength"`
					MaxLength      int  `json:"maxLength"`
					Expire         bool `json:"expire"`
					ExpireDuration int  `json:"expireDuration"`
					Ban            struct {
						CommonPhrase bool     `json:"commonPhrase"`
						Dictionaries []string `json:"dictionaries"`
						Reuse        bool     `json:"reuse"`
					} `json:"ban"`
					Require struct {
						Uppercase bool `json:"uppercase"`
						Lowercase bool `json:"lowercase"`
						Numbers   bool `json:"numbers"`
						Symbols   bool `json:"symbols"`
					} `json:"require"`
				} `json:"passwordPolicy"`
				Logins struct {
					Fails  int      `json:"fails"`
					Verify []string `json:"verify"`
				} `json:"logins"`
				Sessions struct {
					Multiple bool `json:"multiple"`
					Roaming  bool `json:"roaming"`
					Tokens   struct {
						Validity    int `json:"validity"`
						Access      int `json:"access"`
						Inactive    int `json:"inactive"`
						Permissions struct {
							Render string `json:"render"`
						} `json:"permissions"`
						Roles struct {
							Render string `json:"render"`
						} `json:"roles"`
					} `json:"tokens"`
				} `json:"sessions"`
			} `json:"users"`
			Portals []string `json:"portals"`
		} `json:"access"`
		CreatedBy       string      `json:"createdBy"`
		CreatedAt       time.Time   `json:"createdAt"`
		UpdatedAt       time.Time   `json:"updatedAt"`
		DisabledAt      interface{} `json:"disabledAt"`
		DisabledUntil   interface{} `json:"disabledUntil"`
		DisabledMessage interface{} `json:"disabledMessage"`
	} `json:"account"`
	Portals []struct {
		Id        string    `json:"id"`
		Name      string    `json:"name"`
		Url       string    `json:"url"`
		CreatedAt time.Time `json:"createdAt"`
		UpdatedAt time.Time `json:"updatedAt"`
	} `json:"portals"`
}
type RegistrationResponse struct {
	Success bool           `json:"success"`
	Type    string         `json:"type"`
	Data    RegisteredUser `json:"data"`
	Time    int            `json:"time"`
}

func (c *httpClient) fetchKey(ctx context.Context, key string) (out RealmKey, er errorz.Error) {
	var data Data
	var res api.Response[Data]
	c.log.WithField("realm", key).WithField("path", c.baseUrl("realms", key, "keys")).Trace("fetching realm key")
	if res = http.Client[Data](c.log.Entry).Get(ctx, c.baseUrl("realms", key, "keys")); res.HasError() {
		return out, ErrorRealmUnavailable(res.Error, "unknown realm %s", key)
	} else if parseErr := res.ParseDataTo(&data); parseErr != nil {
		return out, ErrorVerificationFailed(parseErr, "failed to parse %T to %T", res.Data, out)
	}
	out = RealmKey{}
	out.SetData(data)
	c.log.WithField("key", key).WithField("body", out).Trace("fetched key")
	return
}

func (c *httpClient) fetchKeys(ctx context.Context, keys []string) (out []RealmKey, err errorz.Error) {
	var realmKey RealmKey
	if len(keys) == 0 {
		if keys, err = c.fetchRealms(ctx); err != nil {
			return out, err
		}
	}
	out = make([]RealmKey, len(keys))
	for i, key := range keys {
		if realmKey, err = c.fetchKey(ctx, key); err != nil {
			return out, err.WithDescription("Failed to fetch key for realm %s", key)
		} else {
			out[i] = realmKey
		}
	}
	return
}

func (c *httpClient) fetchRealms(ctx context.Context) (out []string, e1 errorz.Error) {
	var res api.Response[[]string]
	if res = http.Client[[]string](c.log.Entry).BaseUrl(c.baseUrl()).Get(ctx, "realms"); res.HasError() {
		return out, ErrorRealmUnavailable(res.Error, "failed to list realms")
	} else if parseErr := res.ParseDataTo(&out); parseErr != nil {
		return out, ErrorVerificationFailed(parseErr, "failed to parse %T to %T", res.Data, out)
	}
	return
}

func apiError[T any](log *logr.Logger, errFn func(error) errorz.Error, param api.RequestParam, err error, message string, args ...interface{}) errorz.Error {
	if log == nil {
		return errFn(errors.Wrapf(err, message, args...))
	}
	l := log.Entry
	if param != nil {
		l = l.WithField("param", param)
	}
	if err != nil {
		l = l.WithError(err)
	}
	l.Errorf(message, args...)
	return errFn(errors.Wrapf(err, message, args...))
}

func (c *httpClient) validateToken(realm, tokenString string) (claims *Claims, err error) {
	var footer []byte
	var realmKey *RealmKey
	var token paseto.JSONToken
	if realmKey = c.keys.Get(realm); realmKey == nil {
		return nil, errors.Errorf("could not retrieve RealmKey for realm %s", realm)
	} else if err = c.tokener.Verify(tokenString, realmKey.public, &token, &footer); err != nil {
		return nil, errors.Wrapf(err, "failed to parse token")
	}
	claims = &Claims{JSONToken: token, Footer: map[string]any{}}
	if footer != nil {
		if err = json.Unmarshal(footer, &claims.Footer); err != nil {
			return nil, errors.Wrapf(err, "failed to decode token footer")
		}
	}
	if err = claims.Validate(c.validators...); err != nil {
		return nil, err
	}
	return
}

func (c *httpClient) Verify(ctx context.Context, params TokenRequest) (out User, er errorz.Error) {
	var e error
	var claims *Claims
	if claims, e = c.validateToken(params.Realm, params.Token); e != nil {
		return out, ErrorServiceUnauthorized(e)
	}
	// todo: check if session is still valid
	return *claims.AuthUser(ctx), nil
}

func (c *httpClient) Middleware(next endpoint.Endpoint) endpoint.Endpoint {
	return Authorize(c, next)
}

func (c *httpClient) User(token string) (out User, er errorz.Error) {
	var err error
	var params = TokenRequest{Token: token}
	if params.Realm, err = LoadRealmFromToken(token); err != nil {
		return out, ErrorVerificationFailed(err, "failed to load realm from token")
	}
	return c.Verify(context.TODO(), params)
}

func (c *httpClient) UserCan(token string, permissions ...string) endpoint.Endpoint {
	return func(ctx context.Context, req interface{}) (res interface{}, err error) {
		if user, err := c.User(token); err != nil {
			return res, err
		} else if !user.HasPermission(permissions...) {
			return res, err.WithDescription("you cannot %v", permissions)
		} else {
			return user, nil
		}
	}
}

type RegisterUserRequest struct {
	Username  string          `json:"username"`
	Phone     string          `json:"phone"`
	AccountID uuid.UUID       `json:"accountId"`
	Profile   *ProfileRequest `json:"profile"`
}

type ProfileRequest struct {
	FirstName string `json:"firstName,omitempty"`
	LastName  string `json:"lastName,omitempty"`
}

func (c *httpClient) RegisterUser(ctx context.Context, param RegisterUserRequest) (out RegistrationResponse, err error) {
	out = RegistrationResponse{}
	fmt.Println("Host:", c.hostUrl("api/admin/users"))
	fmt.Println("Header: Authorization", fmt.Sprintf("Bearer %s", ctx.Value(jwt.JWTContextKey)))
	jsonBody, err := json.Marshal(param)
	if err != nil {
		fmt.Printf("Error marshalling JSON: %v\n", err)
		return
	}
	req, err := gohttp.NewRequest("POST", c.hostUrl("api/admin/users"), bytes.NewBuffer(jsonBody))
	if err != nil {
		fmt.Printf("Error creating request: %v\n", err)
		return
	}

	// 3. Set custom headers
	req.Header.Set("Content-Type", "application/json")
	//req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", ctx.Value(jwt.JWTContextKey))) // Example custom header

	// 4. Create an HTTP client and send the request
	client := &gohttp.Client{}
	resp, err := client.Do(req)
	fmt.Println(resp)
	if err != nil {
		fmt.Printf("Error sending request: %v\n", err)
		return
	}
	defer func(Body io.ReadCloser) {
		err := Body.Close()
		if err != nil {
			fmt.Printf("Error closing body: %v\n", err)
		}
	}(resp.Body) // Ensure the response body is closed

	// 5. Read and print the response
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Printf("Error reading response body: %v\n", err)
		return
	}

	err = json.Unmarshal(body, &out)
	if err != nil {
		return
	}
	return
}

func Authorize(client SessionVerifier, next endpoint.Endpoint) endpoint.Endpoint {
	return func(ctx context.Context, req interface{}) (res interface{}, err error) {
		var ok bool
		var user User
		var authRequest TokenRequest
		if tokenString := ctx.Value(jwt.JWTContextKey); tokenString == nil {
			return res, ErrorVerificationFailed(err, "token missing in request")
		} else if authRequest.Token, ok = tokenString.(string); !ok {
			return res, ErrorVerificationFailed(err, "token in unexpected format")
		} else if authRequest.Realm, err = LoadRealmFromToken(authRequest.Token); err != nil {
			return nil, ErrorVerificationFailed(err, "failed to load realm from token")
		} else if user, err = client.Verify(ctx, authRequest); err != nil {
			return res, ErrorVerificationFailed(err, "token verification failed")
		}
		return next(user.InContext(ctx), req)
	}
}
