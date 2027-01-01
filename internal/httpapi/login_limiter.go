package httpapi

import("crypto/sha256";"encoding/hex";"net";"strings";"sync";"time";"github.com/dawoodalbarakani/momken-forge/internal/identity")
type loginBucket struct{started time.Time;attempts int}
type LoginLimiter struct{mu sync.Mutex;buckets map[string]loginBucket;maxAttempts int;window time.Duration;maxKeys int;now func()time.Time}
func NewLoginLimiter(maxAttempts int,window time.Duration,now func()time.Time)*LoginLimiter{if maxAttempts<1{maxAttempts=10};if window<=0{window=time.Minute};if now==nil{now=time.Now};return &LoginLimiter{buckets:map[string]loginBucket{},maxAttempts:maxAttempts,window:window,maxKeys:10000,now:now}}
func(l *LoginLimiter)Allow(key string)(bool,time.Duration){now:=l.now();l.mu.Lock();defer l.mu.Unlock();for k,b:=range l.buckets{if !now.Before(b.started.Add(l.window)){delete(l.buckets,k)}};b,ok:=l.buckets[key];if !ok{if len(l.buckets)>=l.maxKeys{return false,l.window};b=loginBucket{started:now}};if !now.Before(b.started.Add(l.window)){b=loginBucket{started:now}};if b.attempts>=l.maxAttempts{return false,b.started.Add(l.window).Sub(now)};b.attempts++;l.buckets[key]=b;return true,0}
func loginRateLimitKey(remoteAddr,email string)string{ip:=remoteAddr;if host,_,err:=net.SplitHostPort(remoteAddr);err==nil{ip=host};normalized,err:=identity.NormalizeEmail(email);if err!=nil{normalized=strings.ToLower(strings.TrimSpace(email))};if len(normalized)>254{normalized=normalized[:254]};sum:=sha256.Sum256([]byte(ip+"\x00"+normalized));return hex.EncodeToString(sum[:])}
