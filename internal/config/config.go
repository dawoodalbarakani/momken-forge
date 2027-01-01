package config
import("fmt";"net";"os";"strconv";"strings";"time")
type Config struct{Environment string;HTTPAddr string;DatabaseURL string;ShutdownTimeout time.Duration}
func Load()(Config,error){c:=Config{Environment:env("MOMKEN_ENV","development"),HTTPAddr:env("MOMKEN_HTTP_ADDR",":8080"),DatabaseURL:strings.TrimSpace(os.Getenv("MOMKEN_DATABASE_URL")),ShutdownTimeout:10*time.Second}
 if raw:=strings.TrimSpace(os.Getenv("MOMKEN_SHUTDOWN_TIMEOUT"));raw!=""{d,err:=time.ParseDuration(raw);if err!=nil{return Config{},fmt.Errorf("MOMKEN_SHUTDOWN_TIMEOUT: %w",err)};c.ShutdownTimeout=d}
 if raw:=strings.TrimSpace(os.Getenv("MOMKEN_HTTP_PORT"));raw!=""{p,err:=strconv.Atoi(raw);if err!=nil||p<1||p>65535{return Config{},fmt.Errorf("MOMKEN_HTTP_PORT must be an integer between 1 and 65535")};c.HTTPAddr=net.JoinHostPort("",strconv.Itoa(p))}
 if err:=c.Validate();err!=nil{return Config{},err};return c,nil}
func(c Config)Validate()error{switch c.Environment{case "development","test","staging","production":default:return fmt.Errorf("MOMKEN_ENV must be development, test, staging, or production")}
 if strings.TrimSpace(c.HTTPAddr)==""{return fmt.Errorf("HTTP address must not be empty")};_,portText,err:=net.SplitHostPort(c.HTTPAddr);if err!=nil{return fmt.Errorf("HTTP address must be host:port: %w",err)}
 p,err:=strconv.Atoi(portText);if err!=nil||p<1||p>65535{return fmt.Errorf("HTTP address port must be an integer between 1 and 65535")};if c.ShutdownTimeout<=0{return fmt.Errorf("shutdown timeout must be positive")}
 if c.Environment=="production"&&c.DatabaseURL==""{return fmt.Errorf("MOMKEN_DATABASE_URL is required in production")};return nil}
func env(k,f string)string{if v:=strings.TrimSpace(os.Getenv(k));v!=""{return v};return f}
