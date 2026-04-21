package central

import (
	"context"
	"io"
	"net/http"

	"github.com/alexedwards/scs/v2"

	"github.com/Nidnepel/aid-accounting-system/internal/access"
	"github.com/Nidnepel/aid-accounting-system/internal/inventory"
	"github.com/Nidnepel/aid-accounting-system/internal/logistics"
	"github.com/Nidnepel/aid-accounting-system/internal/media"
	"github.com/Nidnepel/aid-accounting-system/internal/reference"
)

type StockService interface {
	CentralStock(ctx context.Context, headquartersID int64) ([]inventory.CentralStockRow, error)
}

type IntakeService interface {
	RegisterIntake(ctx context.Context, command logistics.RegisterIntakeCommand) (logistics.RegisterIntakeResult, error)
}

type CategoryCatalog interface {
	ListCategories(ctx context.Context) ([]reference.Category, error)
}

type CategoryManager interface {
	ListCategories(ctx context.Context) ([]reference.Category, error)
	GetCategory(ctx context.Context, id int64) (reference.Category, error)
	CreateCategory(ctx context.Context, input reference.CreateCategoryInput) (reference.Category, error)
	UpdateCategory(ctx context.Context, input reference.UpdateCategoryInput) (reference.Category, error)
}

type RegionalHeadquartersCatalog interface {
	ListRegionalHeadquarters(ctx context.Context) ([]reference.Headquarters, error)
}

type HeadquartersManager interface {
	ListHeadquarters(ctx context.Context) ([]reference.Headquarters, error)
	ListRegionalHeadquarters(ctx context.Context) ([]reference.Headquarters, error)
	GetHeadquarters(ctx context.Context, id int64) (reference.Headquarters, error)
	CreateHeadquarters(ctx context.Context, input reference.CreateHeadquartersInput) (reference.Headquarters, error)
	UpdateHeadquarters(ctx context.Context, input reference.UpdateHeadquartersInput) (reference.Headquarters, error)
}

type AccountManager interface {
	ListAccounts(ctx context.Context) ([]access.ManagedAccount, error)
	GetAccount(ctx context.Context, id int64) (access.ManagedAccount, error)
	CreateAccount(ctx context.Context, input access.CreateAccountInput) (access.ManagedAccount, error)
	UpdateAccount(ctx context.Context, input access.UpdateAccountInput) (access.ManagedAccount, error)
}

type ShipmentService interface {
	CreateShipment(ctx context.Context, command logistics.CreateShipmentCommand) (logistics.CreateShipmentResult, error)
	PendingShipments(ctx context.Context, originHeadquartersID int64) ([]logistics.PendingShipment, error)
	ShipmentDetail(ctx context.Context, shipmentID, originHeadquartersID int64) (logistics.ShipmentDetail, error)
}

type ShipmentPhotoService interface {
	SaveShipmentPhoto(ctx context.Context, shipmentID int64, originalFilename, contentType string, source io.Reader) (media.ShipmentPhoto, error)
	ListShipmentPhotos(ctx context.Context, shipmentID int64) ([]media.ShipmentPhoto, error)
	OpenShipmentPhoto(ctx context.Context, photoID int64) (media.ShipmentPhoto, io.ReadCloser, error)
}

type Renderer interface {
	Render(w http.ResponseWriter, statusCode int, name string, data any) error
}

type Dependencies struct {
	Renderer            Renderer
	SessionManager      *scs.SessionManager
	StockService        StockService
	IntakeService       IntakeService
	CategoryCatalog     CategoryCatalog
	CategoryManager     CategoryManager
	RegionalHQs         RegionalHeadquartersCatalog
	HeadquartersManager HeadquartersManager
	AccountManager      AccountManager
	ShipmentService     ShipmentService
	ShipmentPhotos      ShipmentPhotoService
}
