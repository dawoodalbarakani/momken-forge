package httpapi

import("crypto/subtle";"encoding/json";"errors";"io";"net/http";"strings";"github.com/dawoodalbarakani/momken-forge/internal/identity")
type loginRequest struct{Email string `json:"email"`;Password string `json:"password"`}
type publicUser struct{ID string `json:"id"`;Email string `json:"email"`;Roles []string `json:"roles"`}
func publicProjection(u identity.User)publicUser{return publicUser{ID:u.ID,Email:u.Email,Roles:u.Roles}}
func(s *Server)login(w http.ResponseWriter,r *http.Request){
 if s.auth==nil{writeError(w,503,"auth_unavailable","authentication is not configured",w.Header().Get("X-Request-ID"));return}
 var input loginRequest;if err:=decodeJSON(w,r,&input);err!=nil||strings.TrimSpace(input.Email)==""||input.Password==""{writeError(w,400,"invalid_request","request body must contain a valid email and password",w.Header().Get("X-Request-ID"));return}
 result,err:=s.auth.Login(r.Context(),input.Email,input.Password);if err!=nil{
  if errors.Is(err,identity.ErrInvalidCredentials){writeError(w,401,"invalid_credentials","email or password is incorrect",w.Header().Get("X-Request-ID"));return}
  s.logger.ErrorContext(r.Context(),"authentication_login_failed","error",err);writeError(w,500,"authentication_failed","unable to complete authentication",w.Header().Get("X-Request-ID"));return
 }
 identity.SetSessionCookie(w,result.Credentials,s.auth.SecureCookies());w.Header().Set("Cache-Control","no-store");writeJSON(w,200,map[string]any{"user":publicProjection(result.User)})
}
func(s *Server)session(w http.ResponseWriter,r *http.Request){
 if s.auth==nil{writeError(w,503,"auth_unavailable","authentication is not configured",w.Header().Get("X-Request-ID"));return}
 token,err:=identity.SessionFromRequest(r);if err!=nil{writeError(w,401,"unauthenticated","authentication required",w.Header().Get("X-Request-ID"));return}
 session,err:=s.auth.ResolveSession(r.Context(),token);if err!=nil{identity.ClearSessionCookie(w,s.auth.SecureCookies());writeError(w,401,"unauthenticated","authentication required",w.Header().Get("X-Request-ID"));return}
 user,err:=s.auth.UserByID(r.Context(),session.UserID);if err!=nil||user.Disabled{identity.ClearSessionCookie(w,s.auth.SecureCookies());writeError(w,401,"unauthenticated","authentication required",w.Header().Get("X-Request-ID"));return}
 w.Header().Set("Cache-Control","no-store");writeJSON(w,200,map[string]any{"user":publicProjection(user)})
}
func(s *Server)logout(w http.ResponseWriter,r *http.Request){
 if s.auth==nil{writeError(w,503,"auth_unavailable","authentication is not configured",w.Header().Get("X-Request-ID"));return}
 token,err:=identity.SessionFromRequest(r);if err!=nil{writeError(w,401,"unauthenticated","authentication required",w.Header().Get("X-Request-ID"));return}
 session,err:=s.auth.ResolveSession(r.Context(),token);if err!=nil{identity.ClearSessionCookie(w,s.auth.SecureCookies());writeError(w,401,"unauthenticated","authentication required",w.Header().Get("X-Request-ID"));return}
 csrfCookie,err:=r.Cookie("momken_csrf");header:=r.Header.Get("X-CSRF-Token")
 if err!=nil||csrfCookie.Value==""||header==""||subtle.ConstantTimeCompare([]byte(csrfCookie.Value),[]byte(header))!=1||!identity.VerifyCSRF(session.CSRFHash,csrfCookie.Value){writeError(w,403,"csrf_failed","CSRF validation failed",w.Header().Get("X-Request-ID"));return}
 if err:=s.auth.Logout(r.Context(),token);err!=nil{s.logger.ErrorContext(r.Context(),"authentication_logout_failed","error",err);writeError(w,500,"logout_failed","unable to complete logout",w.Header().Get("X-Request-ID"));return}
 identity.ClearSessionCookie(w,s.auth.SecureCookies());w.Header().Set("Cache-Control","no-store");writeJSON(w,200,map[string]string{"status":"signed_out"})
}
func decodeJSON(w http.ResponseWriter,r *http.Request,dst any)error{r.Body=http.MaxBytesReader(w,r.Body,1<<20);d:=json.NewDecoder(r.Body);d.DisallowUnknownFields();if err:=d.Decode(dst);err!=nil{return err};var extra any;if err:=d.Decode(&extra);err!=io.EOF{return errors.New("expected one JSON value")};return nil}
