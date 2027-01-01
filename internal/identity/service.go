package identity

import("context";"errors";"strings";"time")
var ErrInvalidCredentials=errors.New("invalid credentials")
var ErrPasswordPolicy=errors.New("password does not meet policy")
var ErrPasswordUnchanged=errors.New("new password must differ from current password")
type UserRepository interface{FindUserByEmail(context.Context,string)(User,error);FindUserByID(context.Context,string)(User,error)}
type AuditEvent struct{Action string;ActorID string;OccurredAt time.Time}
type AuditSink interface{Record(context.Context,AuditEvent)error}
type AuthService struct{users UserRepository;sessions SessionRepository;audit AuditSink;sessionTTL time.Duration;secureCookies bool;now func()time.Time}
type LoginResult struct{User User;Credentials SessionCredentials}
func NewAuthService(users UserRepository,sessions SessionRepository,audit AuditSink,ttl time.Duration,secure bool,now func()time.Time)(*AuthService,error){
 if users==nil||sessions==nil||audit==nil||ttl<=0{return nil,errors.New("user repository, session repository, audit sink, and positive session TTL are required")}
 if now==nil{now=time.Now};return &AuthService{users:users,sessions:sessions,audit:audit,sessionTTL:ttl,secureCookies:secure,now:now},nil
}
func(s *AuthService)Login(ctx context.Context,email,password string)(LoginResult,error){
 normalized,err:=NormalizeEmail(email);if err!=nil{return LoginResult{},ErrInvalidCredentials};user,err:=s.users.FindUserByEmail(ctx,normalized);if err!=nil||user.Disabled{return LoginResult{},ErrInvalidCredentials};valid,err:=VerifyPassword(user.PasswordHash,password);if err!=nil||!valid{return LoginResult{},ErrInvalidCredentials}
 now:=s.now().UTC();session,credentials,err:=NewSession(user.ID,now,s.sessionTTL);if err!=nil{return LoginResult{},err};event:=AuditEvent{Action:"identity.login_succeeded",ActorID:user.ID,OccurredAt:now}
 if writer,ok:=s.sessions.(SessionAuditRepository);ok{if err:=writer.CreateSessionWithAudit(ctx,session,event);err!=nil{return LoginResult{},err}}else{if err:=s.sessions.CreateSession(ctx,session);err!=nil{return LoginResult{},err};if err:=s.audit.Record(ctx,event);err!=nil{_ = s.sessions.DeleteSession(ctx,session.TokenHash);return LoginResult{},errors.New("unable to complete authentication")}}
 user.Email=normalized;return LoginResult{User:user.Clone(),Credentials:credentials},nil
}
func(s *AuthService)ChangePassword(ctx context.Context,token,currentPassword,newPassword string)(LoginResult,error){
 session,err:=s.ResolveSession(ctx,token);if err!=nil{return LoginResult{},ErrSessionNotFound}
 user,err:=s.users.FindUserByID(ctx,session.UserID);if err!=nil||user.Disabled{return LoginResult{},ErrSessionNotFound}
 valid,err:=VerifyPassword(user.PasswordHash,currentPassword);if err!=nil||!valid{return LoginResult{},ErrInvalidCredentials}
 if len(newPassword)<12||len(newPassword)>1024{return LoginResult{},ErrPasswordPolicy}
 same,err:=VerifyPassword(user.PasswordHash,newPassword);if err==nil&&same{return LoginResult{},ErrPasswordUnchanged}
 newHash,err:=HashPassword(newPassword);if err!=nil{return LoginResult{},ErrPasswordPolicy}
 now:=s.now().UTC();nextSession,credentials,err:=NewSession(user.ID,now,s.sessionTTL);if err!=nil{return LoginResult{},err}
 writer,ok:=s.sessions.(PasswordChangeRepository);if !ok{return LoginResult{},errors.New("password change transaction is not supported by the configured repository")}
 event:=AuditEvent{Action:"identity.password_changed",ActorID:user.ID,OccurredAt:now}
 if err:=writer.ChangePasswordAndRotateSession(ctx,user.ID,newHash,nextSession,event);err!=nil{return LoginResult{},err}
 user.PasswordHash=newHash;user.UpdatedAt=now
 return LoginResult{User:user.Clone(),Credentials:credentials},nil
}
func(s *AuthService)ResolveSession(ctx context.Context,token string)(Session,error){if strings.TrimSpace(token)==""{return Session{},ErrSessionNotFound};session,err:=s.sessions.FindSession(ctx,tokenDigest(token));if err!=nil{return Session{},err};if !session.ExpiresAt.After(s.now()){return Session{},ErrSessionNotFound};return session,nil}
func(s *AuthService)UserByID(ctx context.Context,id string)(User,error){if strings.TrimSpace(id)==""{return User{},ErrUserNotFound};return s.users.FindUserByID(ctx,id)}
func(s *AuthService)Logout(ctx context.Context,token string)error{if strings.TrimSpace(token)==""{return nil};return s.sessions.DeleteSession(ctx,tokenDigest(token))}
func(s *AuthService)SecureCookies()bool{return s.secureCookies}
