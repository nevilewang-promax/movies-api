//create tables
package database
import(
	"database/sql"
    _ "github.com/mattn/go-sqlite3"
	"os"
	"path/filepath"
	"fmt"
)



func InitializeSchema(db *sql.DB) error{
	sqlPath:= "database/sql"
	//get all sql file
	entries, err := os.ReadDir(sqlPath) //entries= []DirEntry type is []interface
	if err!=nil{
		return err
	}

	for _, entry:= range entries{
		filename:= entry.Name()
		path:=filepath.Join(sqlPath,filename) //get the correct-formatted path name
		sqlContent,err:= os.ReadFile(path)
		if err!=nil{
			return err
		}
		_,err=db.Exec(string(sqlContent)) //execute sql file content
		if err!= nil{
			return fmt.Errorf("execute %s failed: %w",filename,err) //wrap the error
		}
	}
	return nil
}