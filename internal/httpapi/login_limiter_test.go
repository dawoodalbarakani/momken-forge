package httpapi

import("testing";"time")
func TestLoginLimiterBlocksAfterConfiguredAttemptsAndResets(t *testing.T){now:=time.Date(2027,1,1,0,0,0,0,time.UTC);limiter:=NewLoginLimiter(2,time.Minute,func()time.Time{return now});if ok,_:=limiter.Allow("key");!ok{t.Fatal("first attempt blocked")};if ok,_:=limiter.Allow("key");!ok{t.Fatal("second attempt blocked")};if ok,retry:=limiter.Allow("key");ok||retry!=time.Minute{t.Fatalf("expected one-minute throttle, got %v %v",ok,retry)};now=now.Add(time.Minute);if ok,_:=limiter.Allow("key");!ok{t.Fatal("bucket did not reset")}}
func TestLoginRateLimitKeySeparatesUsersAndNormalizesEmail(t *testing.T){a:=loginRateLimitKey("192.0.2.1:1234"," ADMIN@example.com ");b:=loginRateLimitKey("192.0.2.1:4321","admin@example.com");c:=loginRateLimitKey("192.0.2.1:1234","other@example.com");if a!=b{t.Fatal("same IP and normalized email should share bucket")};if a==c{t.Fatal("different email should have separate bucket")}}
