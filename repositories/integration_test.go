package repositories

// Testes de integração: usam um banco SQLite temporário (criado e apagado a
// cada teste) para validar as regras de negócio junto com o banco de dados,
// exatamente como acontece quando a aplicação está rodando.

import (
	"math"
	"path/filepath"
	"testing"

	"doceaurora.local/app/models"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func quaseIgual(a, b float64) bool {
	return math.Abs(a-b) < 0.001
}

// novoBancoDeTeste cria um banco vazio com todas as tabelas e a configuração da loja.
func novoBancoDeTeste(t *testing.T) *gorm.DB {
	t.Helper()

	caminho := filepath.Join(t.TempDir(), "teste.db")
	db, err := gorm.Open(sqlite.Open(caminho), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("falha ao abrir banco de teste: %v", err)
	}

	// Fecha a conexão ao fim do teste. No Windows, um arquivo aberto não pode
	// ser apagado, e o Go apaga a pasta temporária do banco depois de cada teste.
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatalf("falha ao obter a conexão do banco de teste: %v", err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })

	err = db.AutoMigrate(
		&models.User{},
		&models.Profile{},
		&models.Product{},
		&models.Stock{},
		&models.StoreConfig{},
		&models.Order{},
		&models.OrderDeliveryDetail{},
		&models.ShoppingCart{},
		&models.ShoppingCartItem{},
	)
	if err != nil {
		t.Fatalf("falha ao criar tabelas: %v", err)
	}

	loja := &models.StoreConfig{
		DeliveryPrice:       10,
		DeliveryIsActive:    true,
		PaymentCashIsActive: true,
		PaymentPixIsActive:  true,
		PixKey:              "000.000.000-00",
		PixKeyType:          models.PixTypeCPF,
	}
	if err := db.Create(loja).Error; err != nil {
		t.Fatalf("falha ao criar configuração da loja: %v", err)
	}

	return db
}

// novoCliente cadastra um usuário e devolve o perfil criado automaticamente.
func novoCliente(t *testing.T, db *gorm.DB, email string) models.Profile {
	t.Helper()

	user := &models.User{Email: email, Password: "Cliente@2026", IsActive: true}
	if err := db.Create(user).Error; err != nil {
		t.Fatalf("falha ao cadastrar usuário: %v", err)
	}

	var profile models.Profile
	if err := db.Where("user_id = ?", user.ID).First(&profile).Error; err != nil {
		t.Fatalf("perfil não foi criado para o usuário: %v", err)
	}
	return profile
}

// novoProduto cadastra um produto e lança uma entrada inicial de estoque.
func novoProduto(t *testing.T, db *gorm.DB, profileID uint, preco float64, estoque int) models.Product {
	t.Helper()

	p := &models.Product{
		Name:        "Cupcake de Teste",
		Description: "Produto usado nos testes automatizados",
		Price:       preco,
		Ingredients: "Farinha, ovos, açúcar",
		IsActive:    true,
	}
	if err := db.Create(p).Error; err != nil {
		t.Fatalf("falha ao cadastrar produto: %v", err)
	}

	entrada := &models.Stock{ProfileID: profileID, ProductID: p.ID, Quantity: estoque, Type: models.StockEntrada}
	if err := db.Create(entrada).Error; err != nil {
		t.Fatalf("falha ao lançar estoque inicial: %v", err)
	}

	return *p
}

func estoqueAtual(t *testing.T, db *gorm.DB, productID uint) int {
	t.Helper()
	var p models.Product
	if err := db.First(&p, productID).Error; err != nil {
		t.Fatalf("produto não encontrado: %v", err)
	}
	return p.CurrentStock
}

// ---------- Cadastro de usuário ----------

// CT-I01: cadastro grava senha criptografada e cria o perfil automaticamente.
func TestIntegracao_CadastroDeUsuario(t *testing.T) {
	db := novoBancoDeTeste(t)
	profile := novoCliente(t, db, "marina@doceaurora.local")

	var user models.User
	db.First(&user, profile.UserID)

	if user.Password == "Cliente@2026" {
		t.Fatal("a senha foi gravada em texto puro")
	}
	if err := user.CheckPassword("Cliente@2026"); err != nil {
		t.Error("a senha gravada não confere com a senha cadastrada")
	}
	if user.IsStaff {
		t.Error("novo cliente não pode ser administrador")
	}
}

// CT-I02: não é possível cadastrar dois usuários com o mesmo e-mail.
func TestIntegracao_EmailDuplicado(t *testing.T) {
	db := novoBancoDeTeste(t)
	novoCliente(t, db, "repetido@doceaurora.local")

	duplicado := &models.User{Email: "repetido@doceaurora.local", Password: "OutraSenha123"}
	if err := db.Create(duplicado).Error; err == nil {
		t.Fatal("cadastro com e-mail duplicado deveria falhar")
	}
}

// CT-I03: cadastro com e-mail inválido é recusado antes de gravar.
func TestIntegracao_CadastroInvalido(t *testing.T) {
	db := novoBancoDeTeste(t)

	invalido := &models.User{Email: "sem-arroba", Password: "Cliente@2026"}
	if err := db.Create(invalido).Error; err == nil {
		t.Fatal("cadastro com e-mail inválido deveria falhar")
	}

	var total int64
	db.Model(&models.User{}).Count(&total)
	if total != 0 {
		t.Errorf("nenhum usuário deveria ter sido gravado, mas há %d", total)
	}
}

// ---------- Produto ----------

// CT-I04: produto com preço zero não é cadastrado.
func TestIntegracao_ProdutoSemPreco(t *testing.T) {
	db := novoBancoDeTeste(t)

	p := &models.Product{Name: "Cupcake Grátis", Price: 0}
	if err := db.Create(p).Error; err == nil {
		t.Fatal("produto com preço zero deveria ser recusado")
	}
}

// ---------- Estoque ----------

// CT-I05: entradas somam e saídas subtraem do estoque atual do produto.
func TestIntegracao_MovimentacaoDeEstoque(t *testing.T) {
	db := novoBancoDeTeste(t)
	admin := novoCliente(t, db, "admin@doceaurora.local")
	produto := novoProduto(t, db, admin.ID, 8.90, 30)

	if got := estoqueAtual(t, db, produto.ID); got != 30 {
		t.Fatalf("estoque após entrada = %d, esperado 30", got)
	}

	saida := &models.Stock{ProfileID: admin.ID, ProductID: produto.ID, Quantity: 12, Type: models.StockSaida}
	if err := db.Create(saida).Error; err != nil {
		t.Fatalf("falha ao lançar saída: %v", err)
	}
	if got := estoqueAtual(t, db, produto.ID); got != 18 {
		t.Errorf("estoque após saída de 12 = %d, esperado 18", got)
	}

	entrada := &models.Stock{ProfileID: admin.ID, ProductID: produto.ID, Quantity: 5, Type: models.StockEntrada}
	db.Create(entrada)
	if got := estoqueAtual(t, db, produto.ID); got != 23 {
		t.Errorf("estoque após nova entrada de 5 = %d, esperado 23", got)
	}
}

// ---------- Carrinho ----------

// CT-I06: item do carrinho usa o preço do produto e o total é recalculado.
func TestIntegracao_TotalDoCarrinho(t *testing.T) {
	db := novoBancoDeTeste(t)
	cliente := novoCliente(t, db, "cliente@doceaurora.local")
	baunilha := novoProduto(t, db, cliente.ID, 8.90, 30)
	chocolate := novoProduto(t, db, cliente.ID, 10.90, 30)

	cart := &models.ShoppingCart{ProfileID: cliente.ID}
	if err := db.Create(cart).Error; err != nil {
		t.Fatalf("falha ao criar carrinho: %v", err)
	}

	// O preço enviado (1.00) deve ser ignorado: vale o preço cadastrado no produto.
	itens := []*models.ShoppingCartItem{
		{ShoppingCartID: cart.ID, ProductID: baunilha.ID, Quantity: 2, ItemPrice: 1.00},
		{ShoppingCartID: cart.ID, ProductID: chocolate.ID, Quantity: 1},
	}
	for _, item := range itens {
		if err := db.Create(item).Error; err != nil {
			t.Fatalf("falha ao adicionar item: %v", err)
		}
	}

	var atualizado models.ShoppingCart
	db.Preload("Items").First(&atualizado, cart.ID)

	if !quaseIgual(atualizado.Total, 28.70) {
		t.Errorf("total do carrinho = %.2f, esperado 28.70 (2 x 8,90 + 1 x 10,90)", atualizado.Total)
	}
	if atualizado.CountItems() != 3 {
		t.Errorf("quantidade de itens = %d, esperado 3", atualizado.CountItems())
	}
}

// ---------- Pedido ----------

// CT-I07: fechar o pedido soma a entrega, baixa o estoque e cancelar devolve o estoque.
func TestIntegracao_PedidoBaixaEDevolveEstoque(t *testing.T) {
	db := novoBancoDeTeste(t)
	cliente := novoCliente(t, db, "cliente@doceaurora.local")
	produto := novoProduto(t, db, cliente.ID, 8.90, 10)

	cart := &models.ShoppingCart{ProfileID: cliente.ID}
	db.Create(cart)
	db.Create(&models.ShoppingCartItem{ShoppingCartID: cart.ID, ProductID: produto.ID, Quantity: 3})

	repo := NewOrderRepository(db)
	pedido, err := repo.FindOrCreate(cliente.ID, cart.ID)
	if err != nil {
		t.Fatalf("falha ao criar pedido: %v", err)
	}

	// 3 x 8,90 = 26,70 + entrega de 10,00 = 36,70
	if !quaseIgual(pedido.Total, 36.70) {
		t.Errorf("total do pedido = %.2f, esperado 36.70", pedido.Total)
	}
	if got := estoqueAtual(t, db, produto.ID); got != 7 {
		t.Errorf("estoque após o pedido = %d, esperado 7", got)
	}

	if err := repo.Cancel(pedido.ID); err != nil {
		t.Fatalf("falha ao cancelar pedido: %v", err)
	}

	cancelado, _ := repo.FindById(pedido.ID)
	if cancelado.Status != models.CancelledStatus {
		t.Errorf("status = %q, esperado %q", cancelado.Status, models.CancelledStatus)
	}
	if got := estoqueAtual(t, db, produto.ID); got != 10 {
		t.Errorf("estoque após cancelamento = %d, esperado 10", got)
	}
}

// CT-I08: um cliente não consegue abrir pedido com o carrinho de outro cliente.
func TestIntegracao_PedidoComCarrinhoDeOutroCliente(t *testing.T) {
	db := novoBancoDeTeste(t)
	dono := novoCliente(t, db, "dono@doceaurora.local")
	intruso := novoCliente(t, db, "intruso@doceaurora.local")
	produto := novoProduto(t, db, dono.ID, 8.90, 10)

	cart := &models.ShoppingCart{ProfileID: dono.ID}
	db.Create(cart)
	db.Create(&models.ShoppingCartItem{ShoppingCartID: cart.ID, ProductID: produto.ID, Quantity: 1})

	repo := NewOrderRepository(db)
	if _, err := repo.FindOrCreate(intruso.ID, cart.ID); err == nil {
		t.Fatal("deveria impedir pedido com carrinho de outro cliente")
	}
	if got := estoqueAtual(t, db, produto.ID); got != 10 {
		t.Errorf("estoque não deveria mudar, mas está em %d", got)
	}
}

// CT-I09: retirada na loja não cobra taxa de entrega.
func TestIntegracao_RetiradaSemTaxaDeEntrega(t *testing.T) {
	db := novoBancoDeTeste(t)
	cliente := novoCliente(t, db, "cliente@doceaurora.local")
	produto := novoProduto(t, db, cliente.ID, 8.90, 10)

	cart := &models.ShoppingCart{ProfileID: cliente.ID}
	db.Create(cart)
	db.Create(&models.ShoppingCartItem{ShoppingCartID: cart.ID, ProductID: produto.ID, Quantity: 2})

	repo := NewOrderRepository(db)
	pedido, err := repo.FindOrCreate(cliente.ID, cart.ID)
	if err != nil {
		t.Fatalf("falha ao criar pedido: %v", err)
	}

	pedido.IsDelivery = false
	if err := repo.Update(&pedido); err != nil {
		t.Fatalf("falha ao atualizar pedido: %v", err)
	}

	atualizado, _ := repo.FindById(pedido.ID)
	if atualizado.DeliveryPrice != 0 {
		t.Errorf("taxa de entrega = %.2f, esperado 0", atualizado.DeliveryPrice)
	}
	if !quaseIgual(atualizado.Total, 17.80) {
		t.Errorf("total = %.2f, esperado 17.80", atualizado.Total)
	}
}

// CT-I10: cancelar duas vezes não devolve os itens ao estoque em dobro.
func TestIntegracao_CancelamentoDuplo(t *testing.T) {
	db := novoBancoDeTeste(t)
	cliente := novoCliente(t, db, "cliente@doceaurora.local")
	produto := novoProduto(t, db, cliente.ID, 8.90, 10)

	cart := &models.ShoppingCart{ProfileID: cliente.ID}
	db.Create(cart)
	db.Create(&models.ShoppingCartItem{ShoppingCartID: cart.ID, ProductID: produto.ID, Quantity: 4})

	repo := NewOrderRepository(db)
	pedido, err := repo.FindOrCreate(cliente.ID, cart.ID)
	if err != nil {
		t.Fatalf("falha ao criar pedido: %v", err)
	}

	if err := repo.Cancel(pedido.ID); err != nil {
		t.Fatalf("primeiro cancelamento falhou: %v", err)
	}
	if err := repo.Cancel(pedido.ID); err == nil {
		t.Error("o segundo cancelamento deveria ser recusado")
	}
	if got := estoqueAtual(t, db, produto.ID); got != 10 {
		t.Errorf("estoque = %d, esperado 10 (devolvido uma única vez)", got)
	}
}

// CT-I11: pedido já enviado não pode ser cancelado.
func TestIntegracao_NaoCancelaPedidoEnviado(t *testing.T) {
	db := novoBancoDeTeste(t)
	cliente := novoCliente(t, db, "cliente@doceaurora.local")
	produto := novoProduto(t, db, cliente.ID, 8.90, 10)

	cart := &models.ShoppingCart{ProfileID: cliente.ID}
	db.Create(cart)
	db.Create(&models.ShoppingCartItem{ShoppingCartID: cart.ID, ProductID: produto.ID, Quantity: 2})

	repo := NewOrderRepository(db)
	pedido, err := repo.FindOrCreate(cliente.ID, cart.ID)
	if err != nil {
		t.Fatalf("falha ao criar pedido: %v", err)
	}

	pedido.Status = models.DeliveredStatusSent
	if err := repo.Update(&pedido); err != nil {
		t.Fatalf("falha ao marcar como enviado: %v", err)
	}

	if err := repo.Cancel(pedido.ID); err == nil {
		t.Error("pedido enviado não deveria ser cancelado")
	}
	if got := estoqueAtual(t, db, produto.ID); got != 8 {
		t.Errorf("estoque = %d, esperado 8", got)
	}
}
