package models

import (
	"math"
	"testing"
)

func quaseIgual(a, b float64) bool {
	return math.Abs(a-b) < 0.001
}

// ---------- Usuário ----------

// CT-U05: validação de e-mail e tamanho mínimo da senha no cadastro.
func TestUser_Validate(t *testing.T) {
	casos := []struct {
		nome       string
		user       User
		deveFalhar bool
	}{
		{"dados válidos", User{Email: "cliente@doceaurora.local", Password: "Cliente@2026"}, false},
		{"e-mail inválido", User{Email: "cliente.doceaurora", Password: "Cliente@2026"}, true},
		{"e-mail vazio", User{Email: "", Password: "Cliente@2026"}, true},
		{"senha com menos de 8 caracteres", User{Email: "a@b.com", Password: "1234567"}, true},
		{"senha vazia", User{Email: "a@b.com", Password: ""}, true},
	}

	for _, c := range casos {
		err := c.user.Validate()
		if c.deveFalhar && err == nil {
			t.Errorf("%s: esperava erro de validação", c.nome)
		}
		if !c.deveFalhar && err != nil {
			t.Errorf("%s: erro inesperado: %v", c.nome, err)
		}
	}
}

// CT-U06: login só aceita a senha correta.
func TestUser_CheckPassword(t *testing.T) {
	u := User{Password: "Aurora@2026"}
	if err := u.HashPassword(); err != nil {
		t.Fatalf("erro ao gerar hash: %v", err)
	}

	if err := u.CheckPassword("Aurora@2026"); err != nil {
		t.Error("senha correta foi recusada")
	}
	if err := u.CheckPassword("senhaErrada"); err == nil {
		t.Error("senha incorreta foi aceita")
	}
}

// CT-U07: troca de senha exige a senha antiga e não aceita senha vazia.
func TestUser_UpdatePassword(t *testing.T) {
	u := User{Password: "SenhaAntiga1"}
	_ = u.HashPassword()

	if err := u.UpdatePassword("errada", "NovaSenha123"); err == nil {
		t.Error("deveria recusar troca com senha antiga incorreta")
	}
	if err := u.UpdatePassword("SenhaAntiga1", ""); err == nil {
		t.Error("deveria recusar nova senha vazia")
	}
	if err := u.UpdatePassword("SenhaAntiga1", "NovaSenha123"); err != nil {
		t.Fatalf("troca válida foi recusada: %v", err)
	}
	if err := u.CheckPassword("NovaSenha123"); err != nil {
		t.Error("a nova senha não foi aplicada")
	}
	if err := u.CheckPassword("SenhaAntiga1"); err == nil {
		t.Error("a senha antiga continua funcionando após a troca")
	}
}

// ---------- Produto ----------

// CT-U08: produto precisa de nome e preço maior que zero.
func TestProduct_Validate(t *testing.T) {
	valido := Product{Name: "Cupcake Aurora de Baunilha", Price: 8.90}
	if err := valido.Validate(); err != nil {
		t.Errorf("produto válido foi recusado: %v", err)
	}

	invalidos := map[string]Product{
		"sem nome":       {Name: "", Price: 8.90},
		"preço zero":     {Name: "Cupcake", Price: 0},
		"preço negativo": {Name: "Cupcake", Price: -5},
	}
	for nome, p := range invalidos {
		if err := p.Validate(); err == nil {
			t.Errorf("%s: deveria ser recusado", nome)
		}
	}
}

// ---------- Estoque ----------

// CT-U09: movimentação de estoque exige tipo e quantidade.
func TestStock_Validate(t *testing.T) {
	ok := Stock{ProfileID: 1, ProductID: 1, Quantity: 5, Type: StockEntrada}
	if err := ok.Validate(); err != nil {
		t.Errorf("movimentação válida foi recusada: %v", err)
	}

	semTipo := Stock{ProfileID: 1, ProductID: 1, Quantity: 5}
	if err := semTipo.Validate(); err == nil {
		t.Error("movimentação sem tipo deveria ser recusada")
	}

	semQuantidade := Stock{ProfileID: 1, ProductID: 1, Type: StockSaida}
	if err := semQuantidade.Validate(); err == nil {
		t.Error("movimentação com quantidade zero deveria ser recusada")
	}
}

// ---------- Carrinho ----------

// CT-U10: total do carrinho = soma de preço x quantidade.
func TestShoppingCart_TotalEContagem(t *testing.T) {
	cart := ShoppingCart{
		Items: []ShoppingCartItem{
			{ItemPrice: 8.90, Quantity: 2},
			{ItemPrice: 10.90, Quantity: 1},
		},
	}

	cart.updateTotal()

	if !quaseIgual(cart.Total, 28.70) {
		t.Errorf("total = %.2f, esperado 28.70", cart.Total)
	}
	if cart.CountItems() != 3 {
		t.Errorf("quantidade de itens = %d, esperado 3", cart.CountItems())
	}
}

// CT-U11: carrinho vazio tem total zero.
func TestShoppingCart_Vazio(t *testing.T) {
	cart := ShoppingCart{Total: 50}
	cart.updateTotal()
	if cart.Total != 0 || cart.CountItems() != 0 {
		t.Errorf("carrinho vazio: total=%.2f itens=%d, esperado 0 e 0", cart.Total, cart.CountItems())
	}
}

// ---------- Pedido ----------

// CT-U12: cliente só pode acessar o próprio pedido.
func TestOrder_IsCurrentUserOrder(t *testing.T) {
	o := Order{ProfileID: 7}
	if !o.IsCurrentUserOrder(7) {
		t.Error("o dono do pedido deveria ter acesso")
	}
	if o.IsCurrentUserOrder(8) {
		t.Error("outro cliente não deveria ter acesso ao pedido")
	}
}

// CT-U13: regras para seguir ao pagamento.
func TestOrder_CanProceedToPayment(t *testing.T) {
	casos := []struct {
		nome     string
		status   ShoppingCartStatus
		total    float64
		esperado bool
	}{
		{"pedido em aberto com itens", ActiveStatus, 20, true},
		{"aguardando pagamento com itens", AwaitingPaymentStatus, 20, true},
		{"carrinho vazio", ActiveStatus, 0, false},
		{"pedido cancelado", CancelledStatus, 20, false},
		{"pedido já entregue", DeliveredStatusDelivered, 20, false},
	}
	for _, c := range casos {
		o := Order{Status: c.status, ShoppingCart: ShoppingCart{Total: c.total}}
		if got := o.CanProceedToPayment(); got != c.esperado {
			t.Errorf("%s: CanProceedToPayment = %v, esperado %v", c.nome, got, c.esperado)
		}
		if got := o.CanProceedToCheckout(); got != c.esperado {
			t.Errorf("%s: CanProceedToCheckout = %v, esperado %v", c.nome, got, c.esperado)
		}
	}
}

// CT-U14: redirecionamento ao Pix só quando aguardando pagamento via Pix.
func TestOrder_CanRedirectToPixPayment(t *testing.T) {
	if !(&Order{Status: AwaitingPaymentStatus, PaymentMethod: PixPaymentMethod}).CanRedirectToPixPayment() {
		t.Error("pedido aguardando pagamento via Pix deveria ir para o Pix")
	}
	if (&Order{Status: AwaitingPaymentStatus, PaymentMethod: CashPaymentMethod}).CanRedirectToPixPayment() {
		t.Error("pagamento em dinheiro não deveria ir para o Pix")
	}
	if (&Order{Status: ActiveStatus, PaymentMethod: PixPaymentMethod}).CanRedirectToPixPayment() {
		t.Error("pedido ainda em aberto não deveria ir para o Pix")
	}
}

// CT-U15: só status e formas de pagamento conhecidos são aceitos.
func TestOrder_ValidaStatusEPagamento(t *testing.T) {
	validos := []ShoppingCartStatus{
		ActiveStatus, AwaitingPaymentStatus, PaymentApprovedStatus, ProcessingStatus,
		DeliveredStatusAwaiting, DeliveredStatusSent, DeliveredStatusDelivered, CancelledStatus,
	}
	for _, s := range validos {
		o := Order{Status: s}
		if err := o.validateStatus(); err != nil {
			t.Errorf("status %q deveria ser válido", s)
		}
	}
	if err := (&Order{Status: "Inventado"}).validateStatus(); err == nil {
		t.Error("status desconhecido deveria ser recusado")
	}

	for _, p := range []PaymentMethod{PixPaymentMethod, CashPaymentMethod} {
		if err := (&Order{PaymentMethod: p}).validatePaymentMethod(); err != nil {
			t.Errorf("forma de pagamento %q deveria ser válida", p)
		}
	}
	if err := (&Order{PaymentMethod: "Cartão"}).validatePaymentMethod(); err == nil {
		t.Error("forma de pagamento não suportada deveria ser recusada")
	}
}

// CT-U19: pedido cancelado, enviado ou entregue não pode ser cancelado.
func TestOrder_CanBeCancelled(t *testing.T) {
	podem := []ShoppingCartStatus{ActiveStatus, AwaitingPaymentStatus, PaymentApprovedStatus, ProcessingStatus, DeliveredStatusAwaiting}
	for _, s := range podem {
		if !(&Order{Status: s}).CanBeCancelled() {
			t.Errorf("pedido com status %q deveria poder ser cancelado", s)
		}
	}
	naoPodem := []ShoppingCartStatus{CancelledStatus, DeliveredStatusSent, DeliveredStatusDelivered}
	for _, s := range naoPodem {
		if (&Order{Status: s}).CanBeCancelled() {
			t.Errorf("pedido com status %q não deveria poder ser cancelado", s)
		}
	}
}

// ---------- Perfil ----------

// CT-U16: o pedido só é finalizado com perfil completo.
func TestProfile_IsProfileComplete(t *testing.T) {
	completo := Profile{
		FirstName: "Marina", LastName: "Silva", Address: "Rua das Acácias, 45",
		City: "São Paulo", State: "SP", PostalCode: "01310-100", PhoneNumber: "(11) 98888-2026",
	}
	if !completo.IsProfileComplete() {
		t.Error("perfil com todos os dados deveria estar completo")
	}
	if completo.FullName() != "Marina Silva" {
		t.Errorf("FullName = %q, esperado %q", completo.FullName(), "Marina Silva")
	}

	incompleto := completo
	incompleto.PhoneNumber = ""
	if incompleto.IsProfileComplete() {
		t.Error("perfil sem telefone não deveria estar completo")
	}
}

// ---------- Configuração da loja ----------

// CT-U17: só tipos de chave Pix conhecidos são aceitos.
func TestStoreConfig_ValidatePixType(t *testing.T) {
	for _, tipo := range []pixType{PixTypeEmail, PixTypePhone, PixTypeRandomKey, PixTypeCPF, PixTypeCNPJ} {
		s := StoreConfig{PixKeyType: tipo}
		if err := s.validatePixType(); err != nil {
			t.Errorf("tipo de chave %q deveria ser válido", tipo)
		}
	}
	if err := (&StoreConfig{PixKeyType: "boleto"}).validatePixType(); err == nil {
		t.Error("tipo de chave desconhecido deveria ser recusado")
	}
}

// ---------- Paginação ----------

// CT-U18: paginação usa valores padrão e arredonda o total de páginas para cima.
func TestPagination(t *testing.T) {
	p := NewPagination(0, -1)
	if p.Page != DefaultPage || p.Limit != DefaultLimit {
		t.Errorf("valores padrão incorretos: page=%d limit=%d", p.Page, p.Limit)
	}

	casos := []struct {
		total    int64
		limite   int
		esperado int
	}{
		{0, 8, 0},
		{8, 8, 1},
		{9, 8, 2},
		{16, 8, 2},
		{17, 8, 3},
	}
	for _, c := range casos {
		p := &Pagination{Total: c.total, Limit: c.limite}
		if got := p.TotalPages(); got != c.esperado {
			t.Errorf("TotalPages(total=%d, limite=%d) = %d, esperado %d", c.total, c.limite, got, c.esperado)
		}
	}
}
