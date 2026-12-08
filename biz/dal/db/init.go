package db

import (
	"llab4/pkg/constants"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/schema"
)

var DB *gorm.DB

func Init() {
	var err error
	DB, err = gorm.Open(mysql.Open(constants.MySQLDefaultDSN), &gorm.Config{
		PrepareStmt:                              true,
		SkipDefaultTransaction:                   true,
		DisableForeignKeyConstraintWhenMigrating: true,
		NamingStrategy: schema.NamingStrategy{
			SingularTable: true,
		},
	})
	if err != nil {
		panic(err)
	}
	migrate()
}

func migrate() {
	err := DB.Set("gorm:table_options", "charset=utf8mb4").AutoMigrate(&User{}, &Video{}, &Favorite{}, &Comment{}, &Follows{})
	if err != nil {
		panic("migrate fail" + err.Error())
	}
}
