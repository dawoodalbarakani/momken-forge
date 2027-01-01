package config
import("testing";"time")
func TestConfigValidateDefaults(t *testing.T){c:=Config{Environment:"development",HTTPAddr:":8080",ShutdownTimeout:10*time.Second};if err:=c.Validate();err!=nil{t.Fatal(err)}}
func TestProductionRequiresDatabase(t *testing.T){c:=Config{Environment:"production",HTTPAddr:":8080",ShutdownTimeout:time.Second};if c.Validate()==nil{t.Fatal("expected database URL requirement")};c.DatabaseURL="postgres://forge:secret@localhost/forge";if err:=c.Validate();err!=nil{t.Fatal(err)}}
func TestLoadReadsDatabaseURL(t *testing.T){t.Setenv("MOMKEN_ENV","test");t.Setenv("MOMKEN_HTTP_ADDR",":8080");t.Setenv("MOMKEN_DATABASE_URL","postgres://forge:secret@localhost/forge");t.Setenv("MOMKEN_SHUTDOWN_TIMEOUT","5s");c,err:=Load();if err!=nil{t.Fatal(err)};if c.DatabaseURL==""||c.ShutdownTimeout!=5*time.Second{t.Fatalf("unexpected config %#v",c)}}
