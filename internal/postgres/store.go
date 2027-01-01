package postgres

import("context";"embed";"errors";"fmt";"io/fs";"sort";"strings";"time"
 "github.com/dawoodalbarakani/momken-forge/internal/identity"
 "github.com/jackc/pgx/v5"
 "github.com/jackc/pgx/v5/pgxpool"
)
//go:embed migrations/*.sql
var migrations embed.FS
type Store struct{pool *pgxpool.Pool}
func Open(ctx context.Context,databaseURL string)(*Store,error){
 if strings.TrimSpace(databaseURL)==""{return nil,errors.New("database URL is required")}
 cfg,err:=pgxpool.ParseConfig(databaseURL);if err!=nil{return nil,fmt.Errorf("parse PostgreSQL configuration: %w",err)}
 cfg.MaxConns=10;cfg.MinConns=1;cfg.MaxConnLifetime=time.Hour;cfg.MaxConnIdleTime=30*time.Minute
 pool,err:=pgxpool.NewWithConfig(ctx,cfg);if err!=nil{return nil,fmt.Errorf("create PostgreSQL pool: %w",err)}
 s:=&Store{pool:pool};if err:=s.Ping(ctx);err!=nil{pool.Close();return nil,err};return s,nil
}
func(s *Store)Close(){s.pool.Close()}
func(s *Store)Ping(ctx context.Context)error{if err:=s.pool.Ping(ctx);err!=nil{return fmt.Errorf("PostgreSQL unavailable: %w",err)};return nil}
func(s *Store)Migrate(ctx context.Context)error{
 tx,err:=s.pool.Begin(ctx);if err!=nil{return fmt.Errorf("begin migrations: %w",err)};defer tx.Rollback(ctx)
 if _,err:=tx.Exec(ctx,"SELECT pg_advisory_xact_lock(7312041801)");err!=nil{return fmt.Errorf("lock migrations: %w",err)}
 if _,err:=tx.Exec(ctx,`CREATE TABLE IF NOT EXISTS schema_migrations(version text PRIMARY KEY,applied_at timestamptz NOT NULL DEFAULT now())`);err!=nil{return fmt.Errorf("create migration ledger: %w",err)}
 names,err:=fs.Glob(migrations,"migrations/*.sql");if err!=nil{return err};sort.Strings(names)
 for _,name:=range names{
  version:=strings.TrimSuffix(strings.TrimPrefix(name,"migrations/"),".sql");var exists bool
  if err:=tx.QueryRow(ctx,"SELECT EXISTS(SELECT 1 FROM schema_migrations WHERE version=$1)",version).Scan(&exists);err!=nil{return fmt.Errorf("check migration %s: %w",version,err)}
  if exists{continue};body,err:=migrations.ReadFile(name);if err!=nil{return fmt.Errorf("read migration %s: %w",version,err)}
  if _,err:=tx.Exec(ctx,string(body),pgx.QueryExecModeSimpleProtocol);err!=nil{return fmt.Errorf("apply migration %s: %w",version,err)}
  if _,err:=tx.Exec(ctx,"INSERT INTO schema_migrations(version) VALUES($1)",version);err!=nil{return fmt.Errorf("record migration %s: %w",version,err)}
 }
 if err:=tx.Commit(ctx);err!=nil{return fmt.Errorf("commit migrations: %w",err)};return nil
}
func(s *Store)FindUserByEmail(ctx context.Context,email string)(identity.User,error){return s.findUser(ctx,"WHERE lower(email)=$1",email)}
func(s *Store)FindUserByID(ctx context.Context,id string)(identity.User,error){return s.findUser(ctx,"WHERE id=$1",id)}
func(s *Store)findUser(ctx context.Context,predicate,value string)(identity.User,error){
 var u identity.User;err:=s.pool.QueryRow(ctx,"SELECT id,email,password_hash,disabled,created_at,updated_at FROM users "+predicate,value).Scan(&u.ID,&u.Email,&u.PasswordHash,&u.Disabled,&u.CreatedAt,&u.UpdatedAt)
 if errors.Is(err,pgx.ErrNoRows){return identity.User{},identity.ErrUserNotFound};if err!=nil{return identity.User{},fmt.Errorf("find user: %w",err)}
 rows,err:=s.pool.Query(ctx,"SELECT role_name FROM user_roles WHERE user_id=$1 ORDER BY role_name",u.ID);if err!=nil{return identity.User{},fmt.Errorf("load user roles: %w",err)};defer rows.Close()
 for rows.Next(){var role string;if err:=rows.Scan(&role);err!=nil{return identity.User{},err};u.Roles=append(u.Roles,role)}
 if err:=rows.Err();err!=nil{return identity.User{},err};return u,nil
}
func(s *Store)CreateUser(ctx context.Context,u identity.User,roles []string)error{
 if strings.TrimSpace(u.ID)==""||u.PasswordHash==""{return errors.New("user ID and password hash are required")}
 email,err:=identity.NormalizeEmail(u.Email);if err!=nil{return err};tx,err:=s.pool.Begin(ctx);if err!=nil{return err};defer tx.Rollback(ctx)
 _,err=tx.Exec(ctx,"INSERT INTO users(id,email,password_hash,disabled,created_at,updated_at) VALUES($1,$2,$3,$4,now(),now())",u.ID,email,u.PasswordHash,u.Disabled);if err!=nil{return fmt.Errorf("insert user: %w",err)}
 for _,role:=range roles{tag,err:=tx.Exec(ctx,"INSERT INTO user_roles(user_id,role_name) SELECT $1,name FROM roles WHERE name=$2",u.ID,role);if err!=nil{return err};if tag.RowsAffected()!=1{return fmt.Errorf("unknown role %q",role)}}
 if err:=tx.Commit(ctx);err!=nil{return fmt.Errorf("commit user creation: %w",err)};return nil
}
func(s *Store)CreateSession(ctx context.Context,v identity.Session)error{
 _,err:=s.pool.Exec(ctx,"INSERT INTO sessions(token_hash,csrf_hash,user_id,expires_at,created_at) VALUES($1,$2,$3,$4,$5)",v.TokenHash[:],v.CSRFHash[:],v.UserID,v.ExpiresAt,v.CreatedAt);if err!=nil{return fmt.Errorf("create session: %w",err)};return nil
}
func(s *Store)FindSession(ctx context.Context,key [32]byte)(identity.Session,error){
 var v identity.Session;var token,csrf []byte
 err:=s.pool.QueryRow(ctx,"SELECT token_hash,csrf_hash,user_id,expires_at,created_at FROM sessions WHERE token_hash=$1 AND expires_at>now()",key[:]).Scan(&token,&csrf,&v.UserID,&v.ExpiresAt,&v.CreatedAt)
 if errors.Is(err,pgx.ErrNoRows){return identity.Session{},identity.ErrSessionNotFound};if err!=nil{return identity.Session{},fmt.Errorf("find session: %w",err)}
 if len(token)!=32||len(csrf)!=32{return identity.Session{},errors.New("stored session digest has invalid length")};copy(v.TokenHash[:],token);copy(v.CSRFHash[:],csrf);return v,nil
}
func(s *Store)DeleteSession(ctx context.Context,key [32]byte)error{if _,err:=s.pool.Exec(ctx,"DELETE FROM sessions WHERE token_hash=$1",key[:]);err!=nil{return fmt.Errorf("delete session: %w",err)};return nil}
func(s *Store)Record(ctx context.Context,e identity.AuditEvent)error{_,err:=s.pool.Exec(ctx,"INSERT INTO audit_events(action,actor_id,occurred_at) VALUES($1,$2,$3)",e.Action,e.ActorID,e.OccurredAt);if err!=nil{return fmt.Errorf("record audit event: %w",err)};return nil}
