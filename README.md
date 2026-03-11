## SETUP & INSTALLATION
go mod init rename_pdfs
go get github.com/xuri/excelize/v2

# Always dry-run first to preview
go run rename_pdfs.go -xlsx "/path/to/data.xlsx" -dir "/path/to/pdfs" -dry-run

# Then for real
go run rename_pdfs.go -xlsx "/path/to/data.xlsx" -dir "/path/to/pdfs"



## If your ID column is not column A or name is not column B, adjust with flags:
go run rename_pdfs.go -xlsx "/path/to/data.xlsx" -dir "/path/to/pdfs" -id-col A -name-col C


