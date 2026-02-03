# for AutoMigrate
# 1. Taruh di import
"cbt/internal/modules/billing/list_packages"
# 2. for Automigrate
db.AutoMigrate(&list_packages.Package{})
# Taruh di Route utama

"be-wahcah-cbt/internal/modules/billing/list_packages" 
list_packages.InitRoutes(api, db)

