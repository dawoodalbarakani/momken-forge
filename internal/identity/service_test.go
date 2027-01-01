package identity

import("context";"errors";"testing";"time")
type testUsers struct{user User;err error}
func(r testUsers)FindUserByEmail(_ context.Context,e string)(User,error){if r.err!=nil{return User{},r.err};if e!=r.user.Email{return User{},ErrUserNotFound};return r.user.Clone(),nil}
func(r testUsers)FindUserByID(_ context.Context,id string)(User,error){if r.err!=nil{return User{},r.err};if id!=r.user.ID{return User{},ErrUserNotFound};return r.user.Clone(),nil}
type testSessions struct{values map[[32]byte]Session}
func(r *testSessions)CreateSession(_ context.Context,s Session)error{r.values[s.TokenHash]=s;return nil}
func(r *testSessions)FindSession(_ context.Context,k [32]byte)(Session,error){s,ok:=r.values[k];if !ok{return Session{},ErrSessionNotFound};return s,nil}
func(r *testSessions)DeleteSession(_ context.Context,k [32]byte)error{delete(r.values,k);return nil}
type testAudit struct{events []AuditEvent;err error}
func(a *testAudit)Record(_ context.Context,e AuditEvent)error{if a.err!=nil{return a.err};a.events=append(a.events,e);return nil}
func TestLoginCreatesSessionAndAudits(t *testing.T){
 hash,err:=HashPassword("correct horse battery staple");if err!=nil{t.Fatal(err)}
 now:=time.Date(2027,1,1,0,0,0,0,time.UTC);sessions:=&testSessions{values:map[[32]byte]Session{}};audit:=&testAudit{}
 svc,err:=NewAuthService(testUsers{user:User{ID:"u1",Email:"admin@example.com",PasswordHash:hash}},sessions,audit,time.Hour,true,func()time.Time{return now});if err!=nil{t.Fatal(err)}
 result,err:=svc.Login(context.Background()," ADMIN@example.com ","correct horse battery staple");if err!=nil{t.Fatal(err)}
 if result.User.ID!="u1"||result.Credentials.Token==""||result.Credentials.CSRFToken==""{t.Fatal("missing user or opaque credentials")}
 if len(sessions.values)!=1||len(audit.events)!=1{t.Fatal("session and audit were not persisted")}
 session,err:=svc.ResolveSession(context.Background(),result.Credentials.Token);if err!=nil||session.UserID!="u1"{t.Fatalf("session resolve: %v",err)}
 if !VerifyCSRF(session.CSRFHash,result.Credentials.CSRFToken)||VerifyCSRF(session.CSRFHash,"invalid"){t.Fatal("CSRF digest verification failed")}
}
func TestLoginUsesGenericFailureForUnknownUserAndBadPassword(t *testing.T){
 hash,err:=HashPassword("correct horse battery staple");if err!=nil{t.Fatal(err)};sessions:=&testSessions{values:map[[32]byte]Session{}}
 svc,err:=NewAuthService(testUsers{user:User{ID:"u1",Email:"admin@example.com",PasswordHash:hash}},sessions,&testAudit{},time.Hour,true,time.Now);if err!=nil{t.Fatal(err)}
 if _,err:=svc.Login(context.Background(),"missing@example.com","correct horse battery staple");!errors.Is(err,ErrInvalidCredentials){t.Fatalf("unknown user: %v",err)}
 if _,err:=svc.Login(context.Background(),"admin@example.com","wrong password value");!errors.Is(err,ErrInvalidCredentials){t.Fatalf("bad password: %v",err)}
 if len(sessions.values)!=0{t.Fatal("failed login created a session")}
}
func TestLoginRevokesSessionWhenAuditFails(t *testing.T){
 hash,err:=HashPassword("correct horse battery staple");if err!=nil{t.Fatal(err)};sessions:=&testSessions{values:map[[32]byte]Session{}}
 svc,err:=NewAuthService(testUsers{user:User{ID:"u1",Email:"admin@example.com",PasswordHash:hash}},sessions,&testAudit{err:errors.New("audit unavailable")},time.Hour,true,time.Now);if err!=nil{t.Fatal(err)}
 if _,err:=svc.Login(context.Background(),"admin@example.com","correct horse battery staple");err==nil{t.Fatal("expected audit failure")}
 if len(sessions.values)!=0{t.Fatal("session was not revoked")}
}
func TestResolveSessionRejectsExpired(t *testing.T){
 now:=time.Date(2027,1,1,0,0,0,0,time.UTC);sessions:=&testSessions{values:map[[32]byte]Session{}}
 session,credentials,err:=NewSession("u1",now.Add(-2*time.Hour),time.Hour);if err!=nil{t.Fatal(err)};sessions.values[session.TokenHash]=session
 svc,err:=NewAuthService(testUsers{},sessions,&testAudit{},time.Hour,true,func()time.Time{return now});if err!=nil{t.Fatal(err)}
 if _,err:=svc.ResolveSession(context.Background(),credentials.Token);!errors.Is(err,ErrSessionNotFound){t.Fatalf("expired session accepted: %v",err)}
}
