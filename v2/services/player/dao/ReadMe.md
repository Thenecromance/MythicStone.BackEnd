all model stored in this folder means all data will be saved in the database 

```golang 
type DAO struct{ 
// the data which you want to be saved in the database

model.MySQLTag // if add this tag to DAO models means this object will be saved in mysql 
model.RedisTag // add this tag to DAO models means this object will be saved in the redis to increase the search speed 
}

```