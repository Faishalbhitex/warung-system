package service_test

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"gopkg.in/telebot.v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"warung-system/internal/config"
	"warung-system/internal/model"
	"warung-system/internal/repository"
	"warung-system/internal/service"
)

// MockTeleBot adalah mock untuk telebot.Bot
type MockTeleBot struct {
	mock.Mock
}

func (m *MockTeleBot) Handle(endpoint interface{}, handler telebot.HandlerFunc, middlewares ...telebot.MiddlewareFunc) {
	m.Called(endpoint, handler, middlewares)
}
func (m *MockTeleBot) Send(to telebot.Recipient, what interface{}, opts ...interface{}) (*telebot.Message, error) {
	args := m.Called(to, what, opts)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*telebot.Message), args.Error(1)
}
func (m *MockTeleBot) Delete(msg telebot.Editable) error {
	args := m.Called(msg)
	return args.Error(0)
}
func (m *MockTeleBot) Start() {
	m.Called()
}
func (m *MockTeleBot) Stop() {
	m.Called()
}
func (m *MockTeleBot) Me() (*telebot.User, error) {
	args := m.Called()
	return args.Get(0).(*telebot.User), args.Error(1)
}

// MockProductRepository adalah mock untuk repository.ProductRepository
type MockProductRepository struct {
	mock.Mock
}

func (m *MockProductRepository) GetProductByCode(ctx context.Context, code string) (*model.Product, error) {
	args := m.Called(ctx, code)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.Product), args.Error(1)
}
func (m *MockProductRepository) GetProductByName(ctx context.Context, name string) (*model.Product, error) {
	args := m.Called(ctx, name)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.Product), args.Error(1)
}
func (m *MockProductRepository) GetAllProducts(ctx context.Context) ([]model.Product, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]model.Product), args.Error(1)
}
func (m *MockProductRepository) UpdateFileID(ctx context.Context, productID int64, fileID sql.NullString) error {
	args := m.Called(ctx, productID, fileID)
	return args.Error(0)
}

// MockTelebotContext adalah mock untuk telebot.Context
type MockTelebotContext struct {
	mock.Mock
}

func (m *MockTelebotContext) Send(what interface{}, opts ...interface{}) error {
	args := m.Called(what, opts)
	return args.Error(0)
}
func (m *MockTelebotContext) Chat() *telebot.Chat {
	args := m.Called()
	return args.Get(0).(*telebot.Chat)
}
func (m *MockTelebotContext) Text() string {
	args := m.Called()
	return args.String(0)
}
func (m *MockTelebotContext) Message() *telebot.Message {
	args := m.Called()
	return args.Get(0).(*telebot.Message)
}
func (m *MockTelebotContext) Update() telebot.Update {
	args := m.Called()
	return args.Get(0).(telebot.Update)
}
func (m *MockTelebotContext) Callback() *telebot.Callback {
	args := m.Called()
	return args.Get(0).(*telebot.Callback)
}
func (m *MockTelebotContext) Reply(what interface{}, opts ...interface{}) error {
	args := m.Called(what, opts)
	return args.Error(0)
}
func (m *MockTelebotContext) Edit(what interface{}, opts ...interface{}) error {
	args := m.Called(what, opts)
	return args.Error(0)
}
func (m *MockTelebotContext) EditCaption(caption string, opts ...interface{}) error {
	args := m.Called(caption, opts)
	return args.Error(0)
}
func (m *MockTelebotContext) Delete() error {
	args := m.Called()
	return args.Error(0)
}
func (m *MockTelebotContext) Notify(action telebot.ChatAction) error {
	args := m.Called(action)
	return args.Error(0)
}
func (m *MockTelebotContext) Answer(resp *telebot.QueryResponse) error {
	args := m.Called(resp)
	return args.Error(0)
}
func (m *MockTelebotContext) Respond(resp ...*telebot.CallbackResponse) error {
	args := m.Called(resp)
	return args.Error(0)
}
func (m *MockTelebotContext) Get(key string) interface{} {
	args := m.Called(key)
	return args.Get(0)
}
func (m *MockTelebotContext) Set(key string, val interface{}) {
	m.Called(key, val)
}
func (m *MockTelebotContext) Bot() *telebot.Bot {
	args := m.Called()
	return args.Get(0).(*telebot.Bot)
}
func (m *MockTelebotContext) Query() *telebot.Query {
	args := m.Called()
	return args.Get(0).(*telebot.Query)
}
func (m *MockTelebotContext) InlineResult() *telebot.InlineResult {
	args := m.Called()
	return args.Get(0).(*telebot.InlineResult)
}
func (m *MockTelebotContext) ShippingQuery() *telebot.ShippingQuery {
	args := m.Called()
	return args.Get(0).(*telebot.ShippingQuery)
}
func (m *MockTelebotContext) PreCheckoutQuery() *telebot.PreCheckoutQuery {
	args := m.Called()
	return args.Get(0).(*telebot.PreCheckoutQuery)
}
func (m *MockTelebotContext) Poll() *telebot.Poll {
	args := m.Called()
	return args.Get(0).(*telebot.Poll)
}
func (m *MockTelebotContext) PollAnswer() *telebot.PollAnswer {
	args := m.Called()
	return args.Get(0).(*telebot.PollAnswer)
}
func (m *MockTelebotContext) Sender() *telebot.User {
	args := m.Called()
	return args.Get(0).(*telebot.User)
}
func (m *MockTelebotContext) Recipient() telebot.Recipient {
	args := m.Called()
	return args.Get(0).(telebot.Recipient)
}
func (m *MockTelebotContext) Data() string {
	args := m.Called()
	return args.String(0)
}
func (m *MockTelebotContext) Args() []string {
	args := m.Called()
	return args.Get(0).([]string)
}
func (m *MockTelebotContext) Accept() error {
	args := m.Called()
	return args.Error(0)
}

// TestHandleStart_Success test untuk skenario sukses
func TestHandleStart_Success(t *testing.T) {
	mockBot := new(MockTeleBot)
	mockRepo := new(MockProductRepository)
	mockCtx := new(MockTelebotContext)

	// Buat dummy config
	cfg := &config.Config{
		ImageBaseDir: "/tmp/img",
		DBDSN:        "dummy_dsn",
		BotToken:     "dummy_token",
	}

	botService := service.NewBotService(mockBot, mockRepo, cfg)

	products := []model.Product{
		{ID: 1, Name: "Surya 12"},
		{ID: 2, Name: "LA Bold"},
		{ID: 3, Name: "Marlboro Black"},
	}

	mockRepo.On("GetAllProducts", mock.Anything).Return(products, nil).Once()

	// Ekspektasi untuk c.Send
	mockCtx.On("Send", mock.Anything, mock.Anything).Return(nil).Once()

	err := botService.HandleStart(mockCtx)
	assert.NoError(t, err)

	mockRepo.AssertExpectations(t)
	mockCtx.AssertExpectations(t)
}

// TestHandleStart_RepoError test untuk skenario repository error
func TestHandleStart_RepoError(t *testing.T) {
	mockBot := new(MockTeleBot)
	mockRepo := new(MockProductRepository)
	mockCtx := new(MockTelebotContext)

	cfg := &config.Config{ImageBaseDir: "/tmp/img"}
	botService := service.NewBotService(mockBot, mockRepo, cfg)

	repoError := errors.New("database error")
	mockRepo.On("GetAllProducts", mock.Anything).Return(nil, repoError).Once()

	err := botService.HandleStart(mockCtx)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), repoError.Error())

	mockRepo.AssertExpectations(t)
	mockCtx.AssertNotCalled(t, "Send") // Pastikan tidak ada panggilan Send jika ada error repo
}

// TestHandleProductMessage_Success test untuk skenario sukses
func TestHandleProductMessage_Success(t *testing.T) {
	mockBot := new(MockTeleBot)
	mockRepo := new(MockProductRepository)
	mockCtx := new(MockTelebotContext)

	// Buat direktori dummy untuk gambar test
	testImgDir := filepath.Join(os.TempDir(), "test_img_dir")
	os.MkdirAll(testImgDir, 0755)
	defer os.RemoveAll(testImgDir)

	// Buat file gambar dummy
	dummyImagePath := filepath.Join(testImgDir, "dummy_product.jpg")
	err := os.WriteFile(dummyImagePath, []byte("dummy image content"), 0644)
	assert.NoError(t, err)

	cfg := &config.Config{
		ImageBaseDir: testImgDir,
	}
	botService := service.NewBotService(mockBot, mockRepo, cfg)

	productName := "Dummy Product"
	product := &model.Product{
		ID:           1,
		Name:         productName,
		Code:         "dummy_code",
		PriceBungkus: 25000,
		PriceSlop:    0,
		ImagePath:    "dummy_product.jpg",
		Category:     "rokok",
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	mockCtx.On("Text").Return(productName).Once()
	mockRepo.On("GetProductByName", mock.Anything, productName).Return(product, nil).Once()

	// Ekspektasi untuk s.bot.Send (Pesan "Memproses")
	mockCtx.On("Chat").Return(&telebot.Chat{ID: 123}).Once()
	mockBot.On("Send", &telebot.Chat{ID: 123}, "Memproses permintaan Anda, mohon tunggu sebentar...", mock.Anything).Return(&telebot.Message{ID: 456}, nil).Once()
	
	// Ekspektasi untuk s.bot.Send (Info Produk)
	mockBot.On("Send", &telebot.Chat{ID: 123}, mock.AnythingOfType("string"), mock.AnythingOfType("[]interface {}")).Return(&telebot.Message{}, nil).Once()

	// Ekspektasi untuk s.bot.Delete (Pesan "Memproses")
	mockBot.On("Delete", &telebot.Message{ID: 456}).Return(nil).Once()

	err = botService.HandleProductMessage(mockCtx)
	assert.NoError(t, err)

	mockCtx.AssertExpectations(t)
	mockRepo.AssertExpectations(t)
	mockBot.AssertExpectations(t)

	// Verifikasi response teks (panggilan ke-2 ke Send)
	args := mockBot.Calls[1].Arguments
	response := args.Get(1).(string)
	assert.Contains(t, response, "Dummy Product")
	assert.Contains(t, response, "Rp 25.000")
}

// TestHandleProductMessage_NotFound test untuk produk tidak ditemukan
func TestHandleProductMessage_NotFound(t *testing.T) {
	mockBot := new(MockTeleBot)
	mockRepo := new(MockProductRepository)
	mockCtx := new(MockTelebotContext)

	cfg := &config.Config{ImageBaseDir: "/tmp/img"}
	botService := service.NewBotService(mockBot, mockRepo, cfg)

	productName := "Unknown Product"
	mockCtx.On("Text").Return(productName).Once()
	mockRepo.On("GetProductByName", mock.Anything, productName).Return(nil, nil).Once() // Tidak ditemukan

	// Ekspektasi untuk s.bot.Send (Pesan "Memproses")
	mockCtx.On("Chat").Return(&telebot.Chat{ID: 123}).Once()
	mockBot.On("Send", &telebot.Chat{ID: 123}, "Memproses permintaan Anda, mohon tunggu sebentar...", mock.Anything).Return(&telebot.Message{ID: 456}, nil).Once()

	// Ekspektasi untuk s.bot.Send (Info NOT FOUND)
	mockBot.On("Send", &telebot.Chat{ID: 123}, fmt.Sprintf("Maaf, produk '%s' tidak ditemukan.", productName), mock.Anything).Return(&telebot.Message{}, nil).Once()
	
	// Ekspektasi untuk s.bot.Delete (Pesan "Memproses")
	mockBot.On("Delete", &telebot.Message{ID: 456}).Return(nil).Once()

	err := botService.HandleProductMessage(mockCtx)
	assert.NoError(t, err)

	mockCtx.AssertExpectations(t)
	mockRepo.AssertExpectations(t)
	mockBot.AssertExpectations(t)
}

// TestHandleProductMessage_RepoError test untuk repository error
func TestHandleProductMessage_RepoError(t *testing.T) {
	mockBot := new(MockTeleBot)
	mockRepo := new(MockProductRepository)
	mockCtx := new(MockTelebotContext)

	cfg := &config.Config{ImageBaseDir: "/tmp/img"}
	botService := service.NewBotService(mockBot, mockRepo, cfg)

	productName := "Error Product"
	repoError := errors.New("another database error")
	mockCtx.On("Text").Return(productName).Once()
	mockRepo.On("GetProductByName", mock.Anything, productName).Return(nil, repoError).Once()

	// Ekspektasi untuk s.bot.Send (Pesan "Memproses")
	mockCtx.On("Chat").Return(&telebot.Chat{ID: 123}).Once()
	mockBot.On("Send", &telebot.Chat{ID: 123}, "Memproses permintaan Anda, mohon tunggu sebentar...", mock.Anything).Return(&telebot.Message{ID: 456}, nil).Once()
	
	// Ekspektasi untuk s.bot.Delete (Pesan "Memproses")
	mockBot.On("Delete", &telebot.Message{ID: 456}).Return(nil).Once()

	err := botService.HandleProductMessage(mockCtx)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), repoError.Error())

	mockCtx.AssertExpectations(t)
	mockRepo.AssertExpectations(t)
	mockBot.AssertExpectations(t)
}
