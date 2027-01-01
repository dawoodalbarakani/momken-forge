package postgres

import("context";"fmt";"os";"testing";"time";"github.com/dawoodalbarakani/momken-forge/internal/identity")
func TestPostgresIdentityRepositories(t *testing.T){
 dsn:=os.Getenv("MOMKEN_TEST_DATABASE_URL");if dsn==""{t.Skip("MOMKEN_TEST_DATABASE_URL not configured")}
 ctx,cancel:=context.WithTimeout(context.Background(),20*time.Second);defer cancel();s,err:=Open(ctx,dsn);if err!=nil{t.Fatal(err)};defer s.Close()
 if err:=s.Migrate(ctx);err!=nil{t.Fatal(err)};if err:=s.Migrate(ctx);err!=nil{t.Fatalf("migrations not idempotent: %v",err)}
 id:=fmt.Sprintf("test-user-%d",time.Now().UnixNano());email:=id+"@example.test";hash,err:=identity.HashPassword("correct horse battery staple");if err!=nil{t.Fatal(err)}
 if err:=s.CreateUser(ctx,identity.User{ID:id,Email:email,PasswordHash:hash},[]string{"administrator"});err!=nil{t.Fatal(err)}
 defer s.pool.Exec(context.Background(),"DELETE FROM users WHERE id=$1",id)
 u,err:=s.FindUserByEmail(ctx,email);if err!=nil{t.Fatal(err)};if u.ID!=id||len(u.Roles)!=1||u.Roles[0]!="administrator"{t.Fatalf("unexpected user: %#v",u)}
 byID,err:=s.FindUserByID(ctx,id);if err!=nil||byID.Email!=email{t.Fatalf("lookup by ID: %#v %v",byID,err)}
 session,_,err:=identity.NewSession(id,time.Now().UTC(),time.Hour);if err!=nil{t.Fatal(err)}
 if err:=s.CreateSession(ctx,session);err!=nil{t.Fatal(err)};found,err:=s.FindSession(ctx,session.TokenHash);if err!=nil||found.UserID!=id{t.Fatalf("session lookup: %#v %v",found,err)}
 if err:=s.DeleteSession(ctx,session.TokenHash);err!=nil{t.Fatal(err)};if _,err:=s.FindSession(ctx,session.TokenHash);err!=identity.ErrSessionNotFound{t.Fatalf("expected revoked session: %v",err)}
 if err:=s.Record(ctx,identity.AuditEvent{Action:"test.identity",ActorID:id,OccurredAt:time.Now().UTC()});err!=nil{t.Fatal(err)}
 var count int;if err:=s.pool.QueryRow(ctx,"SELECT count(*) FROM audit_events WHERE actor_id=$1 AND action='test.identity'",id).Scan(&count);err!=nil||count!=1{t.Fatalf("audit missing: %d %v",count,err)}
}
func TestOpenRejectsEmptyDatabaseURL(t *testing.T){if _,err:=Open(context.Background(),"");err==nil{t.Fatal("expected empty URL to fail")}}
