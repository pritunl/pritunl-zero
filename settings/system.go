package settings

var System *system

type system struct {
	Id                             string `bson:"_id"`
	Name                           string `bson:"name"`
	DatabaseVersion                int    `bson:"database_version"`
	Demo                           bool   `bson:"demo"`
	License                        string `bson:"license"`
	LibPath                        string `bson:"lib_path" default:"/var/lib/pritunl-zero"`
	CookieAuthKey                  []byte `bson:"cookie_auth_key"`
	CookieCryptoKey                []byte `bson:"cookie_crypto_key"`
	ProxyCookieAuthKey             []byte `bson:"proxy_cookie_auth_key"`
	ProxyCookieCryptoKey           []byte `bson:"proxy_cookie_crypto_key"`
	ProxyCrossCookieAuthKey        []byte `bson:"proxy_cross_cookie_auth_key"`
	ProxyCrossCookieCryptoKey      []byte `bson:"proxy_cross_cookie_crypto_key"`
	UserCookieAuthKey              []byte `bson:"user_cookie_auth_key"`
	UserCookieCryptoKey            []byte `bson:"user_cookie_crypto_key"`
	NodeTimestampTtl               int    `bson:"node_timestamp_ttl" default:"10"`
	AcmeKeyAlgorithm               string `bson:"acme_key_algorithm" default:"rsa"`
	SshPubKeyLen                   int    `bson:"ssh_pub_key_len" default:"5000"`
	SshHostTokenLen                int    `bson:"ssh_host_token_len" default:"10"`
	HsmResponseTimeout             int    `bson:"hsm_response_timeout" default:"10"`
	DisableBastionHostCertificates bool   `bson:"disable_bastion_host_certificates"`
	BastionDockerImage             string `bson:"bastion_docker_image" default:"docker.io/pritunl/pritunl-bastion"`
	BastionPermitOpen              string `bson:"bastion_permit_open" default:"*:22"`
	ClientCertCacheTtl             int    `bson:"client_cert_cache_ttl" default:"60"`
	TaskRunnerCheck                int    `bson:"task_runner_check" default:"60"`
	TaskRunnerHeartbeat            int    `bson:"task_runner_heartbeat" default:"20"`
	TaskRunnerTtl                  int    `bson:"task_runner_ttl" default:"60"`
	TaskRunnerCooldown             int    `bson:"task_runner_cooldown" default:"65"`
	NtpServer                      string `bson:"ntp_server" default:"time.cloudflare.com:123"`
	NtpMaxSkew                     int    `bson:"ntp_max_skew" default:"3"`
	TwilioAccount                  string `bson:"twilio_account"`
	TwilioSecret                   string `bson:"twilio_secret"`
	TwilioNumber                   string `bson:"twilio_number"`
}

func newSystem() interface{} {
	return &system{
		Id: "system",
	}
}

func updateSystem(data interface{}) {
	System = data.(*system)
}

func init() {
	register("system", newSystem, updateSystem)
}
