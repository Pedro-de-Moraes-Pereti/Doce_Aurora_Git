package database

import (
	"doceaurora.local/app/models"
	"gorm.io/gorm"
	"log"
)

const (
	adminEmail               = "admin@doceaurora.local"
	adminPassword            = "Aurora@2026"
	clientEmail              = "cliente@doceaurora.local"
	clientPassword           = "Cliente@2026"
	storePhysicalEmail       = "contato@doceaurora.local"
	storePhysicalAddress     = "Rua das Flores, 120"
	storePhysicalCity        = "São Paulo"
	storePhysicalState       = "SP"
	storePhysicalPostalCode  = "01000-000"
	storePhysicalPhoneNumber = "(11) 4000-2026"
	storePixKey              = "000.000.000-00"
)

type Seeder interface {
	Seed(db *gorm.DB) error
}

type UserAdminSeeder struct{}

func (s UserAdminSeeder) Seed(db *gorm.DB) error {
	admin := &models.User{
		Email:    adminEmail,
		Password: adminPassword,
		IsActive: true,
		IsStaff:  true,
	}
	return createRecordIfNotExists(db, admin, "email = ?", admin.Email, "AdminUser")
}

type UserClientSeeder struct{}

func (s UserClientSeeder) Seed(db *gorm.DB) error {
	client := &models.User{
		Email:    clientEmail,
		Password: clientPassword,
		IsActive: true,
		IsStaff:  false,
	}

	var existing models.User
	result := db.Where("email = ?", client.Email).First(&existing)
	if result.Error == gorm.ErrRecordNotFound {
		if err := db.Create(client).Error; err != nil {
			return err
		}
		existing = *client
	} else if result.Error != nil {
		return result.Error
	}

	// Garante que a conta de demonstração permaneça como cliente comum.
	if err := db.Model(&existing).Updates(map[string]interface{}{
		"is_active": true,
		"is_staff":  false,
	}).Error; err != nil {
		return err
	}

	var profile models.Profile
	if err := db.Where("user_id = ?", existing.ID).First(&profile).Error; err != nil {
		return err
	}

	return db.Model(&profile).Updates(map[string]interface{}{
		"first_name":   "Marina",
		"last_name":    "Silva",
		"address":      "Rua das Acácias, 45",
		"city":         "São Paulo",
		"state":        "SP",
		"postal_code":  "01310-100",
		"phone_number": "(11) 98888-2026",
	}).Error
}

type StoreConfigSeeder struct{}

func (s StoreConfigSeeder) Seed(db *gorm.DB) error {
	storeConfig := &models.StoreConfig{
		DeliveryPrice:            10,
		DeliveryIsActive:         true,
		PhysicalStoreEmail:       storePhysicalEmail,
		PhysicalStoreAddress:     storePhysicalAddress,
		PhysicalStoreCity:        storePhysicalCity,
		PhysicalStoreState:       storePhysicalState,
		PhysicalStorePostalCode:  storePhysicalPostalCode,
		PhysicalStorePhoneNumber: storePhysicalPhoneNumber,
		PaymentCashIsActive:      true,
		PaymentPixIsActive:       true,
		PixKey:                   storePixKey,
		PixKeyType:               models.PixTypeCPF,
	}
	return createRecordIfNotExists(db, storeConfig, "physical_store_email = ?", storeConfig.PhysicalStoreEmail, "StoreConfig")
}

// ProductSeeder adiciona um catálogo inicial completo à loja.
// As imagens são fotografias reais hospedadas pelo Unsplash e liberadas
// para uso sob a licença do Unsplash. Os links das páginas originais estão
// documentados no arquivo CREDITOS_FOTOS.md na raiz do projeto.
type ProductSeeder struct{}

func (s ProductSeeder) Seed(db *gorm.DB) error {
	products := []models.Product{
		{
			Name:         "Cupcake Aurora de Baunilha",
			Description:  "Massa macia de baunilha com cobertura cremosa e confeitos delicados.",
			Price:        8.90,
			Ingredients:  "Farinha de trigo, ovos, leite, manteiga, açúcar, baunilha, creme e confeitos.",
			Image:        "https://images.unsplash.com/photo-1723638111013-4a9e360a3ce1?auto=format&fit=crop&fm=jpg&ixlib=rb-4.1.0&q=80&w=1200",
			Thumbnail:    "https://images.unsplash.com/photo-1723638111013-4a9e360a3ce1?auto=format&fit=crop&fm=jpg&ixlib=rb-4.1.0&q=70&w=500",
			CurrentStock: 30,
			IsActive:     true,
		},
		{
			Name:         "Cupcake Chocolate Intenso",
			Description:  "Cupcake de chocolate com cobertura de cacau, perfeito para quem ama sabores marcantes.",
			Price:        10.90,
			Ingredients:  "Farinha de trigo, ovos, leite, manteiga, açúcar, cacau, chocolate e creme.",
			Image:        "https://images.unsplash.com/photo-1572519487026-7b65c9c7d1f6?auto=format&fit=crop&fm=jpg&ixlib=rb-4.1.0&q=80&w=1200",
			Thumbnail:    "https://images.unsplash.com/photo-1572519487026-7b65c9c7d1f6?auto=format&fit=crop&fm=jpg&ixlib=rb-4.1.0&q=70&w=500",
			CurrentStock: 25,
			IsActive:     true,
		},
		{
			Name:         "Cupcake Morango Rosé",
			Description:  "Baunilha leve com cobertura rosada e toque frutado de morango.",
			Price:        9.90,
			Ingredients:  "Farinha de trigo, ovos, leite, manteiga, açúcar, baunilha, morango e creme.",
			Image:        "https://images.unsplash.com/photo-1771016833963-9556ae87d2ca?auto=format&fit=crop&fm=jpg&ixlib=rb-4.1.0&q=80&w=1200",
			Thumbnail:    "https://images.unsplash.com/photo-1771016833963-9556ae87d2ca?auto=format&fit=crop&fm=jpg&ixlib=rb-4.1.0&q=70&w=500",
			CurrentStock: 22,
			IsActive:     true,
		},
		{
			Name:         "Cupcake Limão Dourado",
			Description:  "Cupcake cítrico e refrescante, com cobertura suave e acabamento alegre.",
			Price:        9.50,
			Ingredients:  "Farinha de trigo, ovos, leite, manteiga, açúcar, limão, creme e confeitos.",
			Image:        "https://images.unsplash.com/photo-1771016833930-859834ab08ad?auto=format&fit=crop&fm=jpg&ixlib=rb-4.1.0&q=80&w=1200",
			Thumbnail:    "https://images.unsplash.com/photo-1771016833930-859834ab08ad?auto=format&fit=crop&fm=jpg&ixlib=rb-4.1.0&q=70&w=500",
			CurrentStock: 20,
			IsActive:     true,
		},
		{
			Name:         "Cupcake Nuvem de Baunilha",
			Description:  "Massa amanteigada com uma generosa cobertura branca, leve e aveludada.",
			Price:        8.50,
			Ingredients:  "Farinha de trigo, ovos, leite, manteiga, açúcar, baunilha e creme de confeiteiro.",
			Image:        "https://images.unsplash.com/photo-1723638174646-5322cd088233?auto=format&fit=crop&fm=jpg&ixlib=rb-4.1.0&q=80&w=1200",
			Thumbnail:    "https://images.unsplash.com/photo-1723638174646-5322cd088233?auto=format&fit=crop&fm=jpg&ixlib=rb-4.1.0&q=70&w=500",
			CurrentStock: 24,
			IsActive:     true,
		},
		{
			Name:         "Cupcake Red Velvet Celebration",
			Description:  "Massa inspirada no clássico red velvet com cobertura cremosa e confeitos vermelhos.",
			Price:        11.90,
			Ingredients:  "Farinha de trigo, ovos, manteiga, açúcar, cacau, baunilha, creme e confeitos.",
			Image:        "https://images.unsplash.com/photo-1771016834074-5821f7864f99?auto=format&fit=crop&fm=jpg&ixlib=rb-4.1.0&q=80&w=1200",
			Thumbnail:    "https://images.unsplash.com/photo-1771016834074-5821f7864f99?auto=format&fit=crop&fm=jpg&ixlib=rb-4.1.0&q=70&w=500",
			CurrentStock: 18,
			IsActive:     true,
		},
		{
			Name:         "Cupcake Festa Doce",
			Description:  "Uma opção festiva com cobertura de baunilha e confeitos coloridos para comemorações.",
			Price:        9.90,
			Ingredients:  "Farinha de trigo, ovos, leite, manteiga, açúcar, baunilha, creme e confeitos coloridos.",
			Image:        "https://images.unsplash.com/photo-1771016834008-bebf78150faa?auto=format&fit=crop&fm=jpg&ixlib=rb-4.1.0&q=80&w=1200",
			Thumbnail:    "https://images.unsplash.com/photo-1771016834008-bebf78150faa?auto=format&fit=crop&fm=jpg&ixlib=rb-4.1.0&q=70&w=500",
			CurrentStock: 26,
			IsActive:     true,
		},
		{
			Name:         "Cupcake Pérola Doce",
			Description:  "Cupcake delicado com cobertura amanteigada e pequenas pérolas decorativas.",
			Price:        10.50,
			Ingredients:  "Farinha de trigo, ovos, leite, manteiga, açúcar, baunilha, creme e confeitos perolados.",
			Image:        "https://images.unsplash.com/photo-1771016834116-5cd3ea378526?auto=format&fit=crop&fm=jpg&ixlib=rb-4.1.0&q=80&w=1200",
			Thumbnail:    "https://images.unsplash.com/photo-1771016834116-5cd3ea378526?auto=format&fit=crop&fm=jpg&ixlib=rb-4.1.0&q=70&w=500",
			CurrentStock: 19,
			IsActive:     true,
		},
		{
			Name:         "Cupcake Clássico da Casa",
			Description:  "Receita clássica da Doce Aurora, com massa fofinha e cobertura cremosa.",
			Price:        8.90,
			Ingredients:  "Farinha de trigo, ovos, leite, manteiga, açúcar, baunilha e creme.",
			Image:        "https://images.unsplash.com/photo-1564653277870-07949b063cd8?auto=format&fit=crop&fm=jpg&ixlib=rb-4.1.0&q=80&w=1200",
			Thumbnail:    "https://images.unsplash.com/photo-1564653277870-07949b063cd8?auto=format&fit=crop&fm=jpg&ixlib=rb-4.1.0&q=70&w=500",
			CurrentStock: 28,
			IsActive:     true,
		},
		{
			Name:         "Box Degustação Doce Aurora",
			Description:  "Seleção especial inspirada nos sabores da casa, ideal para compartilhar ou presentear.",
			Price:        39.90,
			Ingredients:  "Seleção de cupcakes com massas de baunilha e chocolate, coberturas variadas e confeitos.",
			Image:        "https://images.unsplash.com/photo-1771016834074-5821f7864f99?auto=format&fit=crop&fm=jpg&ixlib=rb-4.1.0&q=80&w=1200",
			Thumbnail:    "https://images.unsplash.com/photo-1771016834074-5821f7864f99?auto=format&fit=crop&fm=jpg&ixlib=rb-4.1.0&q=70&w=500",
			CurrentStock: 12,
			IsActive:     true,
		},
	}

	adminProfileID, err := findAdminProfileID(db)
	if err != nil {
		return err
	}

	for i := range products {
		product := &products[i]
		initialStock := product.CurrentStock

		var existing models.Product
		result := db.Where("name = ?", product.Name).First(&existing)
		if result.Error == nil {
			// Mantém preço e status do catálogo atualizados, mas NÃO sobrescreve o
			// estoque: ele é sempre a soma das movimentações (entradas e saídas).
			if err := db.Model(&existing).Updates(map[string]interface{}{
				"description": product.Description,
				"price":       product.Price,
				"ingredients": product.Ingredients,
				"image":       product.Image,
				"thumbnail":   product.Thumbnail,
				"is_active":   true,
			}).Error; err != nil {
				return err
			}
			product = &existing
		} else if result.Error != gorm.ErrRecordNotFound {
			return result.Error
		} else if err := db.Create(product).Error; err != nil {
			return err
		}

		if err := ensureInitialStock(db, product.ID, adminProfileID, initialStock); err != nil {
			return err
		}
	}
	return nil
}

// findAdminProfileID devolve o perfil do administrador, usado como responsável
// pela entrada inicial de estoque dos produtos de exemplo.
func findAdminProfileID(db *gorm.DB) (uint, error) {
	var admin models.User
	if err := db.Where("email = ?", adminEmail).First(&admin).Error; err != nil {
		return 0, err
	}
	var profile models.Profile
	if err := db.Where("user_id = ?", admin.ID).First(&profile).Error; err != nil {
		return 0, err
	}
	return profile.ID, nil
}

// ensureInitialStock registra a entrada inicial de estoque de um produto de
// exemplo, caso o administrador ainda não tenha lançado nenhuma entrada para ele.
// (Entradas feitas por clientes são devoluções de pedidos cancelados e não contam.) Antes, o estoque inicial
// era gravado direto no produto, sem movimentação: na primeira venda o sistema
// recalculava o estoque pela soma das movimentações e ele ficava negativo.
func ensureInitialStock(db *gorm.DB, productID, profileID uint, quantity int) error {
	if quantity <= 0 {
		return nil
	}

	var entries int64
	if err := db.Model(&models.Stock{}).
		Where("product_id = ? AND type = ? AND profile_id = ?", productID, models.StockEntrada, profileID).
		Count(&entries).Error; err != nil {
		return err
	}
	if entries > 0 {
		return nil
	}

	return db.Create(&models.Stock{
		ProfileID: profileID,
		ProductID: productID,
		Quantity:  quantity,
		Type:      models.StockEntrada,
	}).Error
}

func createRecordIfNotExists(db *gorm.DB, value interface{}, query string, args ...interface{}) error {
	if err := db.FirstOrCreate(value, append([]interface{}{query}, args...)...).Error; err != nil {
		log.Printf("Failed to create %T: %v", value, err)
		return err
	}
	return nil
}

func SeedDatabase(db *gorm.DB) error {
	seeders := []Seeder{
		UserAdminSeeder{},
		UserClientSeeder{},
		StoreConfigSeeder{},
		ProductSeeder{},
	}
	for _, seeder := range seeders {
		if err := seeder.Seed(db); err != nil {
			return err
		}
	}
	return nil
}
