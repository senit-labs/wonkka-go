// Code generated from the Wonkka API contract. DO NOT EDIT.

package wonkka

import (
	"context"
	"encoding/json"
	"net/url"
)

// Resources is every resource of the API, as the fields of a Client.
type Resources struct {
	Account       *AccountResource
	Locations     *LocationsResource
	Products      *ProductsResource
	Discounts     *DiscountsResource
	Customers     *CustomersResource
	Records       *RecordsResource
	Conversations *ConversationsResource
	Surveys       *SurveysResource
	Assistant     *AssistantResource
	Orders        *OrdersResource
	Bookings      *BookingsResource
	Classes       *ClassesResource
	Enrollments   *EnrollmentsResource
	Memberships   *MembershipsResource
	Access        *AccessResource
	Payments      *PaymentsResource
	WorkOrders    *WorkOrdersResource
	DiningRoom    *DiningRoomResource
	Invoices      *InvoicesResource
	Webhooks      *WebhooksResource
	Events        *EventsResource
}

func newResources(c *Client) Resources {
	var r Resources
	r.Account = &AccountResource{client: c}
	r.Locations = &LocationsResource{client: c}
	r.Products = &ProductsResource{client: c}
	r.Discounts = &DiscountsResource{client: c}
	r.Customers = &CustomersResource{client: c}
	r.Records = &RecordsResource{client: c}
	r.Conversations = &ConversationsResource{client: c}
	r.Surveys = &SurveysResource{client: c}
	r.Assistant = &AssistantResource{client: c}
	r.Orders = &OrdersResource{client: c}
	r.Bookings = &BookingsResource{client: c}
	r.Classes = &ClassesResource{client: c}
	r.Enrollments = &EnrollmentsResource{client: c}
	r.Memberships = &MembershipsResource{client: c}
	r.Access = &AccessResource{client: c}
	r.Payments = &PaymentsResource{client: c}
	r.WorkOrders = &WorkOrdersResource{client: c}
	r.DiningRoom = &DiningRoomResource{client: c}
	r.Invoices = &InvoicesResource{client: c}
	r.Webhooks = &WebhooksResource{client: c}
	r.Events = &EventsResource{client: c}
	return r
}

// AccountResource is the account of the API: client.Account.
type AccountResource struct{ client *Client }

// Retrieve calls GET /account: retrieve the account.
func (r *AccountResource) Retrieve(ctx context.Context) (*Account, error) {
	var out Account
	if err := r.client.do(ctx, "GET", "/account", nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// LocationsResource is the locations of the API: client.Locations.
type LocationsResource struct{ client *Client }

// LocationsListParams is the query of Locations.List. A nil field is left out.
type LocationsListParams struct {
	Limit  *int64
	Cursor *string
}

func (p *LocationsListParams) query() url.Values {
	query := url.Values{}
	if p == nil {
		return query
	}
	setQuery(query, "limit", p.Limit)
	setQuery(query, "cursor", p.Cursor)
	return query
}

func (p *LocationsListParams) setCursor(cursor *string) { p.Cursor = cursor }

// List calls GET /locations: list locations.
func (r *LocationsResource) List(ctx context.Context, params *LocationsListParams) (*LocationList, error) {
	var out LocationList
	if err := r.client.do(ctx, "GET", "/locations", params.query(), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// ProductsResource is the products of the API: client.Products.
type ProductsResource struct{ client *Client }

// ProductsListParams is the query of Products.List. A nil field is left out.
type ProductsListParams struct {
	Limit        *int64
	Cursor       *string
	LocationID   *string
	Active       *bool
	UpdatedAfter *string
	CategoryID   *string
	// One of: item, family, bundle.
	Kind     *string
	ParentID *string
}

func (p *ProductsListParams) query() url.Values {
	query := url.Values{}
	if p == nil {
		return query
	}
	setQuery(query, "limit", p.Limit)
	setQuery(query, "cursor", p.Cursor)
	setQuery(query, "location_id", p.LocationID)
	setQuery(query, "active", p.Active)
	setQuery(query, "updated_after", p.UpdatedAfter)
	setQuery(query, "category_id", p.CategoryID)
	setQuery(query, "kind", p.Kind)
	setQuery(query, "parent_id", p.ParentID)
	return query
}

func (p *ProductsListParams) setCursor(cursor *string) { p.Cursor = cursor }

// List calls GET /products: list products.
func (r *ProductsResource) List(ctx context.Context, params *ProductsListParams) (*ProductList, error) {
	var out ProductList
	if err := r.client.do(ctx, "GET", "/products", params.query(), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// ProductsRetrieveParams is the query of Products.Retrieve. A nil field is left
// out.
type ProductsRetrieveParams struct {
	LocationID *string
}

func (p *ProductsRetrieveParams) query() url.Values {
	query := url.Values{}
	if p == nil {
		return query
	}
	setQuery(query, "location_id", p.LocationID)
	return query
}

// Retrieve calls GET /products/{id}: retrieve a product.
func (r *ProductsResource) Retrieve(ctx context.Context, id string, params *ProductsRetrieveParams) (*Product, error) {
	segment, err := pathID(id)
	if err != nil {
		return nil, err
	}
	var out Product
	if err := r.client.do(ctx, "GET", "/products/"+segment, params.query(), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// ProductsSyncParams is the query of Products.Sync. A nil field is left out.
type ProductsSyncParams struct {
	LocationID *string
}

func (p *ProductsSyncParams) query() url.Values {
	query := url.Values{}
	if p == nil {
		return query
	}
	setQuery(query, "location_id", p.LocationID)
	return query
}

// Sync calls POST /products/batch: sync products.
func (r *ProductsResource) Sync(ctx context.Context, body *ProductSyncRequest, params *ProductsSyncParams) (*ProductSync, error) {
	var out ProductSync
	if err := r.client.do(ctx, "POST", "/products/batch", params.query(), body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// ProductsDeleteParams is the query of Products.Delete. A nil field is left
// out.
type ProductsDeleteParams struct {
	LocationID *string
}

func (p *ProductsDeleteParams) query() url.Values {
	query := url.Values{}
	if p == nil {
		return query
	}
	setQuery(query, "location_id", p.LocationID)
	return query
}

// Delete calls POST /products/{id}/delete: delete a product.
func (r *ProductsResource) Delete(ctx context.Context, id string, body *DeleteProductBody, params *ProductsDeleteParams) (*ProductDeleted, error) {
	segment, err := pathID(id)
	if err != nil {
		return nil, err
	}
	var out ProductDeleted
	if err := r.client.do(ctx, "POST", "/products/"+segment+"/delete", params.query(), body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// ProductsAdjustStockParams is the query of Products.AdjustStock. A nil field
// is left out.
type ProductsAdjustStockParams struct {
	LocationID *string
}

func (p *ProductsAdjustStockParams) query() url.Values {
	query := url.Values{}
	if p == nil {
		return query
	}
	setQuery(query, "location_id", p.LocationID)
	return query
}

// AdjustStock calls POST /products/{id}/stock: adjust a product's stock.
func (r *ProductsResource) AdjustStock(ctx context.Context, id string, body *ProductStockAdjustRequest, params *ProductsAdjustStockParams) (*Product, error) {
	segment, err := pathID(id)
	if err != nil {
		return nil, err
	}
	var out Product
	if err := r.client.do(ctx, "POST", "/products/"+segment+"/stock", params.query(), body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// ProductsListStockAdjustmentsParams is the query of
// Products.ListStockAdjustments. A nil field is left out.
type ProductsListStockAdjustmentsParams struct {
	Limit      *int64
	Cursor     *string
	LocationID *string
}

func (p *ProductsListStockAdjustmentsParams) query() url.Values {
	query := url.Values{}
	if p == nil {
		return query
	}
	setQuery(query, "limit", p.Limit)
	setQuery(query, "cursor", p.Cursor)
	setQuery(query, "location_id", p.LocationID)
	return query
}

func (p *ProductsListStockAdjustmentsParams) setCursor(cursor *string) { p.Cursor = cursor }

// ListStockAdjustments calls GET /products/{id}/stock-adjustments: list a
// product's stock adjustments.
func (r *ProductsResource) ListStockAdjustments(ctx context.Context, id string, params *ProductsListStockAdjustmentsParams) (*StockAdjustmentList, error) {
	segment, err := pathID(id)
	if err != nil {
		return nil, err
	}
	var out StockAdjustmentList
	if err := r.client.do(ctx, "GET", "/products/"+segment+"/stock-adjustments", params.query(), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// ProductsSetAvailabilityParams is the query of Products.SetAvailability. A nil
// field is left out.
type ProductsSetAvailabilityParams struct {
	LocationID *string
}

func (p *ProductsSetAvailabilityParams) query() url.Values {
	query := url.Values{}
	if p == nil {
		return query
	}
	setQuery(query, "location_id", p.LocationID)
	return query
}

// SetAvailability calls POST /products/availability: mark products as sold out
// or available.
func (r *ProductsResource) SetAvailability(ctx context.Context, body *ProductAvailabilityRequest, params *ProductsSetAvailabilityParams) (*ProductAvailabilityList, error) {
	var out ProductAvailabilityList
	if err := r.client.do(ctx, "POST", "/products/availability", params.query(), body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// ProductsSetOptionAnswersAvailabilityParams is the query of
// Products.SetOptionAnswersAvailability. A nil field is left out.
type ProductsSetOptionAnswersAvailabilityParams struct {
	LocationID *string
}

func (p *ProductsSetOptionAnswersAvailabilityParams) query() url.Values {
	query := url.Values{}
	if p == nil {
		return query
	}
	setQuery(query, "location_id", p.LocationID)
	return query
}

// SetOptionAnswersAvailability calls POST /product-options/availability: mark
// option answers sold out or back.
func (r *ProductsResource) SetOptionAnswersAvailability(ctx context.Context, body *OptionAnswerAvailabilityRequest, params *ProductsSetOptionAnswersAvailabilityParams) (*OptionAnswerAvailabilityList, error) {
	var out OptionAnswerAvailabilityList
	if err := r.client.do(ctx, "POST", "/product-options/availability", params.query(), body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// ProductsSyncOptionsParams is the query of Products.SyncOptions. A nil field
// is left out.
type ProductsSyncOptionsParams struct {
	LocationID *string
}

func (p *ProductsSyncOptionsParams) query() url.Values {
	query := url.Values{}
	if p == nil {
		return query
	}
	setQuery(query, "location_id", p.LocationID)
	return query
}

// SyncOptions calls PUT /products/{id}/options: sync a product's options.
func (r *ProductsResource) SyncOptions(ctx context.Context, id string, body *ProductOptionsSyncRequest, params *ProductsSyncOptionsParams) (*Product, error) {
	segment, err := pathID(id)
	if err != nil {
		return nil, err
	}
	var out Product
	if err := r.client.do(ctx, "PUT", "/products/"+segment+"/options", params.query(), body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// ProductsListCategoriesParams is the query of Products.ListCategories. A nil
// field is left out.
type ProductsListCategoriesParams struct {
	Limit      *int64
	Cursor     *string
	LocationID *string
}

func (p *ProductsListCategoriesParams) query() url.Values {
	query := url.Values{}
	if p == nil {
		return query
	}
	setQuery(query, "limit", p.Limit)
	setQuery(query, "cursor", p.Cursor)
	setQuery(query, "location_id", p.LocationID)
	return query
}

func (p *ProductsListCategoriesParams) setCursor(cursor *string) { p.Cursor = cursor }

// ListCategories calls GET /categories: list categories.
func (r *ProductsResource) ListCategories(ctx context.Context, params *ProductsListCategoriesParams) (*CategoryList, error) {
	var out CategoryList
	if err := r.client.do(ctx, "GET", "/categories", params.query(), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// DiscountsResource is the discounts of the API: client.Discounts.
type DiscountsResource struct{ client *Client }

// DiscountsListPromotionsParams is the query of Discounts.ListPromotions. A nil
// field is left out.
type DiscountsListPromotionsParams struct {
	Limit      *int64
	Cursor     *string
	LocationID *string
}

func (p *DiscountsListPromotionsParams) query() url.Values {
	query := url.Values{}
	if p == nil {
		return query
	}
	setQuery(query, "limit", p.Limit)
	setQuery(query, "cursor", p.Cursor)
	setQuery(query, "location_id", p.LocationID)
	return query
}

func (p *DiscountsListPromotionsParams) setCursor(cursor *string) { p.Cursor = cursor }

// ListPromotions calls GET /promotions: list promotions.
func (r *DiscountsResource) ListPromotions(ctx context.Context, params *DiscountsListPromotionsParams) (*PromotionList, error) {
	var out PromotionList
	if err := r.client.do(ctx, "GET", "/promotions", params.query(), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// DiscountsListCodesParams is the query of Discounts.ListCodes. A nil field is
// left out.
type DiscountsListCodesParams struct {
	Limit      *int64
	Cursor     *string
	LocationID *string
}

func (p *DiscountsListCodesParams) query() url.Values {
	query := url.Values{}
	if p == nil {
		return query
	}
	setQuery(query, "limit", p.Limit)
	setQuery(query, "cursor", p.Cursor)
	setQuery(query, "location_id", p.LocationID)
	return query
}

func (p *DiscountsListCodesParams) setCursor(cursor *string) { p.Cursor = cursor }

// ListCodes calls GET /discount-codes: list discount codes.
func (r *DiscountsResource) ListCodes(ctx context.Context, params *DiscountsListCodesParams) (*DiscountCodeList, error) {
	var out DiscountCodeList
	if err := r.client.do(ctx, "GET", "/discount-codes", params.query(), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// DiscountsCreateCodeParams is the query of Discounts.CreateCode. A nil field
// is left out.
type DiscountsCreateCodeParams struct {
	LocationID *string
}

func (p *DiscountsCreateCodeParams) query() url.Values {
	query := url.Values{}
	if p == nil {
		return query
	}
	setQuery(query, "location_id", p.LocationID)
	return query
}

// CreateCode calls POST /discount-codes: create a discount code.
func (r *DiscountsResource) CreateCode(ctx context.Context, body *DiscountCodeCreate, params *DiscountsCreateCodeParams) (*DiscountCode, error) {
	var out DiscountCode
	if err := r.client.do(ctx, "POST", "/discount-codes", params.query(), body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// DiscountsValidateCodeParams is the query of Discounts.ValidateCode. A nil
// field is left out.
type DiscountsValidateCodeParams struct {
	LocationID *string
}

func (p *DiscountsValidateCodeParams) query() url.Values {
	query := url.Values{}
	if p == nil {
		return query
	}
	setQuery(query, "location_id", p.LocationID)
	return query
}

// ValidateCode calls POST /discount-codes/validate: check a discount code.
func (r *DiscountsResource) ValidateCode(ctx context.Context, body *DiscountCodeValidate, params *DiscountsValidateCodeParams) (*DiscountCodeValidation, error) {
	var out DiscountCodeValidation
	if err := r.client.do(ctx, "POST", "/discount-codes/validate", params.query(), body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// DiscountsListLoyaltyProgramsParams is the query of
// Discounts.ListLoyaltyPrograms. A nil field is left out.
type DiscountsListLoyaltyProgramsParams struct {
	Limit      *int64
	Cursor     *string
	LocationID *string
}

func (p *DiscountsListLoyaltyProgramsParams) query() url.Values {
	query := url.Values{}
	if p == nil {
		return query
	}
	setQuery(query, "limit", p.Limit)
	setQuery(query, "cursor", p.Cursor)
	setQuery(query, "location_id", p.LocationID)
	return query
}

func (p *DiscountsListLoyaltyProgramsParams) setCursor(cursor *string) { p.Cursor = cursor }

// ListLoyaltyPrograms calls GET /loyalty-programs: list loyalty cards.
func (r *DiscountsResource) ListLoyaltyPrograms(ctx context.Context, params *DiscountsListLoyaltyProgramsParams) (*LoyaltyProgramList, error) {
	var out LoyaltyProgramList
	if err := r.client.do(ctx, "GET", "/loyalty-programs", params.query(), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// DiscountsRetrieveCustomerLoyaltyParams is the query of
// Discounts.RetrieveCustomerLoyalty. A nil field is left out.
type DiscountsRetrieveCustomerLoyaltyParams struct {
	LocationID *string
}

func (p *DiscountsRetrieveCustomerLoyaltyParams) query() url.Values {
	query := url.Values{}
	if p == nil {
		return query
	}
	setQuery(query, "location_id", p.LocationID)
	return query
}

// RetrieveCustomerLoyalty calls GET /customers/{id}/loyalty: retrieve a
// customer's loyalty cards.
func (r *DiscountsResource) RetrieveCustomerLoyalty(ctx context.Context, id string, params *DiscountsRetrieveCustomerLoyaltyParams) (*CustomerLoyalty, error) {
	segment, err := pathID(id)
	if err != nil {
		return nil, err
	}
	var out CustomerLoyalty
	if err := r.client.do(ctx, "GET", "/customers/"+segment+"/loyalty", params.query(), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// DiscountsListGiftCardsParams is the query of Discounts.ListGiftCards. A nil
// field is left out.
type DiscountsListGiftCardsParams struct {
	Limit      *int64
	Cursor     *string
	LocationID *string
	CustomerID *string
}

func (p *DiscountsListGiftCardsParams) query() url.Values {
	query := url.Values{}
	if p == nil {
		return query
	}
	setQuery(query, "limit", p.Limit)
	setQuery(query, "cursor", p.Cursor)
	setQuery(query, "location_id", p.LocationID)
	setQuery(query, "customer_id", p.CustomerID)
	return query
}

func (p *DiscountsListGiftCardsParams) setCursor(cursor *string) { p.Cursor = cursor }

// ListGiftCards calls GET /gift-cards: list gift cards.
func (r *DiscountsResource) ListGiftCards(ctx context.Context, params *DiscountsListGiftCardsParams) (*GiftCardList, error) {
	var out GiftCardList
	if err := r.client.do(ctx, "GET", "/gift-cards", params.query(), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// RetrieveGiftCard calls GET /gift-cards/{id}: retrieve a gift card.
func (r *DiscountsResource) RetrieveGiftCard(ctx context.Context, id string) (*GiftCard, error) {
	segment, err := pathID(id)
	if err != nil {
		return nil, err
	}
	var out GiftCard
	if err := r.client.do(ctx, "GET", "/gift-cards/"+segment, nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// DiscountsCreateGiftCardParams is the query of Discounts.CreateGiftCard. A nil
// field is left out.
type DiscountsCreateGiftCardParams struct {
	LocationID *string
}

func (p *DiscountsCreateGiftCardParams) query() url.Values {
	query := url.Values{}
	if p == nil {
		return query
	}
	setQuery(query, "location_id", p.LocationID)
	return query
}

// CreateGiftCard calls POST /gift-cards: sell a gift card.
func (r *DiscountsResource) CreateGiftCard(ctx context.Context, body *GiftCardCreate, params *DiscountsCreateGiftCardParams) (*GiftCard, error) {
	var out GiftCard
	if err := r.client.do(ctx, "POST", "/gift-cards", params.query(), body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// CancelGiftCard calls POST /gift-cards/{id}/cancel: cancel a gift card.
func (r *DiscountsResource) CancelGiftCard(ctx context.Context, id string, body *CancelGiftCardBody) (*GiftCard, error) {
	segment, err := pathID(id)
	if err != nil {
		return nil, err
	}
	var out GiftCard
	if err := r.client.do(ctx, "POST", "/gift-cards/"+segment+"/cancel", nil, body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// CustomersResource is the customers of the API: client.Customers.
type CustomersResource struct{ client *Client }

// CustomersListParams is the query of Customers.List. A nil field is left out.
type CustomersListParams struct {
	Limit          *int64
	Cursor         *string
	Phone          *string
	Email          *string
	DocumentNumber *string
	ExternalID     *string
	UpdatedAfter   *string
	Query          *string
}

func (p *CustomersListParams) query() url.Values {
	query := url.Values{}
	if p == nil {
		return query
	}
	setQuery(query, "limit", p.Limit)
	setQuery(query, "cursor", p.Cursor)
	setQuery(query, "phone", p.Phone)
	setQuery(query, "email", p.Email)
	setQuery(query, "document_number", p.DocumentNumber)
	setQuery(query, "external_id", p.ExternalID)
	setQuery(query, "updated_after", p.UpdatedAfter)
	setQuery(query, "query", p.Query)
	return query
}

func (p *CustomersListParams) setCursor(cursor *string) { p.Cursor = cursor }

// List calls GET /customers: list customers.
func (r *CustomersResource) List(ctx context.Context, params *CustomersListParams) (*CustomerList, error) {
	var out CustomerList
	if err := r.client.do(ctx, "GET", "/customers", params.query(), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Retrieve calls GET /customers/{id}: retrieve a customer.
func (r *CustomersResource) Retrieve(ctx context.Context, id string) (*Customer, error) {
	segment, err := pathID(id)
	if err != nil {
		return nil, err
	}
	var out Customer
	if err := r.client.do(ctx, "GET", "/customers/"+segment, nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// CustomersSyncParams is the query of Customers.Sync. A nil field is left out.
type CustomersSyncParams struct {
	LocationID *string
}

func (p *CustomersSyncParams) query() url.Values {
	query := url.Values{}
	if p == nil {
		return query
	}
	setQuery(query, "location_id", p.LocationID)
	return query
}

// Sync calls PUT /customers/{id}: create or update a customer.
func (r *CustomersResource) Sync(ctx context.Context, id string, body *CustomerWrite, params *CustomersSyncParams) (*Customer, error) {
	segment, err := pathID(id)
	if err != nil {
		return nil, err
	}
	var out Customer
	if err := r.client.do(ctx, "PUT", "/customers/"+segment, params.query(), body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// CustomersRetrieveInsightsParams is the query of Customers.RetrieveInsights. A
// nil field is left out.
type CustomersRetrieveInsightsParams struct {
	LocationID *string
}

func (p *CustomersRetrieveInsightsParams) query() url.Values {
	query := url.Values{}
	if p == nil {
		return query
	}
	setQuery(query, "location_id", p.LocationID)
	return query
}

// RetrieveInsights calls GET /customers/{id}/insights: retrieve a customer's
// insights.
func (r *CustomersResource) RetrieveInsights(ctx context.Context, id string, params *CustomersRetrieveInsightsParams) (*CustomerInsights, error) {
	segment, err := pathID(id)
	if err != nil {
		return nil, err
	}
	var out CustomerInsights
	if err := r.client.do(ctx, "GET", "/customers/"+segment+"/insights", params.query(), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// RetrieveNotes calls GET /customers/{id}/notes: retrieve a customer's notes.
func (r *CustomersResource) RetrieveNotes(ctx context.Context, id string) (*CustomerNotes, error) {
	segment, err := pathID(id)
	if err != nil {
		return nil, err
	}
	var out CustomerNotes
	if err := r.client.do(ctx, "GET", "/customers/"+segment+"/notes", nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// UpdateNotes calls PUT /customers/{id}/notes: replace a customer's notes.
func (r *CustomersResource) UpdateNotes(ctx context.Context, id string, body *CustomerNotesWrite) (*CustomerNotes, error) {
	segment, err := pathID(id)
	if err != nil {
		return nil, err
	}
	var out CustomerNotes
	if err := r.client.do(ctx, "PUT", "/customers/"+segment+"/notes", nil, body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// RecordsResource is the records of the API: client.Records.
type RecordsResource struct{ client *Client }

// RecordsListTypesParams is the query of Records.ListTypes. A nil field is left
// out.
type RecordsListTypesParams struct {
	Limit      *int64
	Cursor     *string
	LocationID *string
}

func (p *RecordsListTypesParams) query() url.Values {
	query := url.Values{}
	if p == nil {
		return query
	}
	setQuery(query, "limit", p.Limit)
	setQuery(query, "cursor", p.Cursor)
	setQuery(query, "location_id", p.LocationID)
	return query
}

func (p *RecordsListTypesParams) setCursor(cursor *string) { p.Cursor = cursor }

// ListTypes calls GET /record-types: list record types.
func (r *RecordsResource) ListTypes(ctx context.Context, params *RecordsListTypesParams) (*RecordTypeList, error) {
	var out RecordTypeList
	if err := r.client.do(ctx, "GET", "/record-types", params.query(), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// RecordsRetrieveCustomerStandingParams is the query of
// Records.RetrieveCustomerStanding. A nil field is left out.
type RecordsRetrieveCustomerStandingParams struct {
	LocationID   *string
	AttendeeName *string
}

func (p *RecordsRetrieveCustomerStandingParams) query() url.Values {
	query := url.Values{}
	if p == nil {
		return query
	}
	setQuery(query, "location_id", p.LocationID)
	setQuery(query, "attendee_name", p.AttendeeName)
	return query
}

// RetrieveCustomerStanding calls GET /customers/{id}/record-standing: retrieve
// how a customer stands with their records.
func (r *RecordsResource) RetrieveCustomerStanding(ctx context.Context, id string, params *RecordsRetrieveCustomerStandingParams) (*CustomerRecordStanding, error) {
	segment, err := pathID(id)
	if err != nil {
		return nil, err
	}
	var out CustomerRecordStanding
	if err := r.client.do(ctx, "GET", "/customers/"+segment+"/record-standing", params.query(), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// RecordsListCustomerParams is the query of Records.ListCustomer. A nil field
// is left out.
type RecordsListCustomerParams struct {
	Limit        *int64
	Cursor       *string
	LocationID   *string
	RecordTypeID *string
}

func (p *RecordsListCustomerParams) query() url.Values {
	query := url.Values{}
	if p == nil {
		return query
	}
	setQuery(query, "limit", p.Limit)
	setQuery(query, "cursor", p.Cursor)
	setQuery(query, "location_id", p.LocationID)
	setQuery(query, "record_type_id", p.RecordTypeID)
	return query
}

func (p *RecordsListCustomerParams) setCursor(cursor *string) { p.Cursor = cursor }

// ListCustomer calls GET /customers/{id}/records: list a customer's records.
func (r *RecordsResource) ListCustomer(ctx context.Context, id string, params *RecordsListCustomerParams) (*CustomerRecordList, error) {
	segment, err := pathID(id)
	if err != nil {
		return nil, err
	}
	var out CustomerRecordList
	if err := r.client.do(ctx, "GET", "/customers/"+segment+"/records", params.query(), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// RecordsCreateRequestParams is the query of Records.CreateRequest. A nil field
// is left out.
type RecordsCreateRequestParams struct {
	LocationID *string
}

func (p *RecordsCreateRequestParams) query() url.Values {
	query := url.Values{}
	if p == nil {
		return query
	}
	setQuery(query, "location_id", p.LocationID)
	return query
}

// CreateRequest calls POST /record-requests: ask a customer for a record.
func (r *RecordsResource) CreateRequest(ctx context.Context, body *RecordRequestCreate, params *RecordsCreateRequestParams) (*RecordRequest, error) {
	var out RecordRequest
	if err := r.client.do(ctx, "POST", "/record-requests", params.query(), body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// CancelRequest calls POST /record-requests/{id}/cancel: cancel a record
// request.
func (r *RecordsResource) CancelRequest(ctx context.Context, id string, body *CancelRecordRequestBody) (*RecordRequest, error) {
	segment, err := pathID(id)
	if err != nil {
		return nil, err
	}
	var out RecordRequest
	if err := r.client.do(ctx, "POST", "/record-requests/"+segment+"/cancel", nil, body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// ConversationsResource is the conversations of the API: client.Conversations.
type ConversationsResource struct{ client *Client }

// ConversationsListParams is the query of Conversations.List. A nil field is
// left out.
type ConversationsListParams struct {
	Limit      *int64
	Cursor     *string
	LocationID *string
	// One of: open, resolved.
	State          *string
	NeedsAttention *bool
	Unread         *bool
	CustomerID     *string
	Phone          *string
	LabelID        *string
	Query          *string
}

func (p *ConversationsListParams) query() url.Values {
	query := url.Values{}
	if p == nil {
		return query
	}
	setQuery(query, "limit", p.Limit)
	setQuery(query, "cursor", p.Cursor)
	setQuery(query, "location_id", p.LocationID)
	setQuery(query, "state", p.State)
	setQuery(query, "needs_attention", p.NeedsAttention)
	setQuery(query, "unread", p.Unread)
	setQuery(query, "customer_id", p.CustomerID)
	setQuery(query, "phone", p.Phone)
	setQuery(query, "label_id", p.LabelID)
	setQuery(query, "query", p.Query)
	return query
}

func (p *ConversationsListParams) setCursor(cursor *string) { p.Cursor = cursor }

// List calls GET /conversations: list conversations.
func (r *ConversationsResource) List(ctx context.Context, params *ConversationsListParams) (*ConversationList, error) {
	var out ConversationList
	if err := r.client.do(ctx, "GET", "/conversations", params.query(), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Retrieve calls GET /conversations/{id}: retrieve a conversation.
func (r *ConversationsResource) Retrieve(ctx context.Context, id string) (*Conversation, error) {
	segment, err := pathID(id)
	if err != nil {
		return nil, err
	}
	var out Conversation
	if err := r.client.do(ctx, "GET", "/conversations/"+segment, nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// ConversationsListMessagesParams is the query of Conversations.ListMessages. A
// nil field is left out.
type ConversationsListMessagesParams struct {
	Limit  *int64
	Cursor *string
}

func (p *ConversationsListMessagesParams) query() url.Values {
	query := url.Values{}
	if p == nil {
		return query
	}
	setQuery(query, "limit", p.Limit)
	setQuery(query, "cursor", p.Cursor)
	return query
}

func (p *ConversationsListMessagesParams) setCursor(cursor *string) { p.Cursor = cursor }

// ListMessages calls GET /conversations/{id}/messages: list a conversation's
// messages.
func (r *ConversationsResource) ListMessages(ctx context.Context, id string, params *ConversationsListMessagesParams) (*MessageList, error) {
	segment, err := pathID(id)
	if err != nil {
		return nil, err
	}
	var out MessageList
	if err := r.client.do(ctx, "GET", "/conversations/"+segment+"/messages", params.query(), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// SendMessage calls POST /conversations/{id}/messages: send a message.
func (r *ConversationsResource) SendMessage(ctx context.Context, id string, body *MessageSend) (*Message, error) {
	segment, err := pathID(id)
	if err != nil {
		return nil, err
	}
	var out Message
	if err := r.client.do(ctx, "POST", "/conversations/"+segment+"/messages", nil, body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Hold calls POST /conversations/{id}/hold: take a conversation.
func (r *ConversationsResource) Hold(ctx context.Context, id string, body *HoldConversationBody) (*Conversation, error) {
	segment, err := pathID(id)
	if err != nil {
		return nil, err
	}
	var out Conversation
	if err := r.client.do(ctx, "POST", "/conversations/"+segment+"/hold", nil, body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Release calls POST /conversations/{id}/release: give a conversation back.
func (r *ConversationsResource) Release(ctx context.Context, id string, body *ReleaseConversationBody) (*Conversation, error) {
	segment, err := pathID(id)
	if err != nil {
		return nil, err
	}
	var out Conversation
	if err := r.client.do(ctx, "POST", "/conversations/"+segment+"/release", nil, body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Resolve calls POST /conversations/{id}/resolve: resolve a conversation.
func (r *ConversationsResource) Resolve(ctx context.Context, id string, body *ResolveConversationBody) (*Conversation, error) {
	segment, err := pathID(id)
	if err != nil {
		return nil, err
	}
	var out Conversation
	if err := r.client.do(ctx, "POST", "/conversations/"+segment+"/resolve", nil, body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// SurveysResource is the surveys of the API: client.Surveys.
type SurveysResource struct{ client *Client }

// SurveysListResponsesParams is the query of Surveys.ListResponses. A nil field
// is left out.
type SurveysListResponsesParams struct {
	Limit      *int64
	Cursor     *string
	LocationID *string
	// One of: service, agent.
	Kind *string
	// One of: great, good, poor, helpful, unhelpful.
	Rating         *string
	CustomerID     *string
	RespondedAfter *string
}

func (p *SurveysListResponsesParams) query() url.Values {
	query := url.Values{}
	if p == nil {
		return query
	}
	setQuery(query, "limit", p.Limit)
	setQuery(query, "cursor", p.Cursor)
	setQuery(query, "location_id", p.LocationID)
	setQuery(query, "kind", p.Kind)
	setQuery(query, "rating", p.Rating)
	setQuery(query, "customer_id", p.CustomerID)
	setQuery(query, "responded_after", p.RespondedAfter)
	return query
}

func (p *SurveysListResponsesParams) setCursor(cursor *string) { p.Cursor = cursor }

// ListResponses calls GET /survey-responses: list survey responses.
func (r *SurveysResource) ListResponses(ctx context.Context, params *SurveysListResponsesParams) (*SurveyResponseList, error) {
	var out SurveyResponseList
	if err := r.client.do(ctx, "GET", "/survey-responses", params.query(), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// AssistantResource is the assistant of the API: client.Assistant.
type AssistantResource struct{ client *Client }

// AssistantRetrieveKnowledgeParams is the query of Assistant.RetrieveKnowledge.
// A nil field is left out.
type AssistantRetrieveKnowledgeParams struct {
	LocationID *string
}

func (p *AssistantRetrieveKnowledgeParams) query() url.Values {
	query := url.Values{}
	if p == nil {
		return query
	}
	setQuery(query, "location_id", p.LocationID)
	return query
}

// RetrieveKnowledge calls GET /assistant/knowledge: retrieve the assistant's
// knowledge.
func (r *AssistantResource) RetrieveKnowledge(ctx context.Context, params *AssistantRetrieveKnowledgeParams) (*AssistantKnowledge, error) {
	var out AssistantKnowledge
	if err := r.client.do(ctx, "GET", "/assistant/knowledge", params.query(), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// AssistantUpdateKnowledgeParams is the query of Assistant.UpdateKnowledge. A
// nil field is left out.
type AssistantUpdateKnowledgeParams struct {
	LocationID *string
}

func (p *AssistantUpdateKnowledgeParams) query() url.Values {
	query := url.Values{}
	if p == nil {
		return query
	}
	setQuery(query, "location_id", p.LocationID)
	return query
}

// UpdateKnowledge calls PUT /assistant/knowledge: update the assistant's
// knowledge.
func (r *AssistantResource) UpdateKnowledge(ctx context.Context, body *AssistantKnowledgeWrite, params *AssistantUpdateKnowledgeParams) (*AssistantKnowledge, error) {
	var out AssistantKnowledge
	if err := r.client.do(ctx, "PUT", "/assistant/knowledge", params.query(), body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// OrdersResource is the orders of the API: client.Orders.
type OrdersResource struct{ client *Client }

// OrdersListParams is the query of Orders.List. A nil field is left out.
type OrdersListParams struct {
	Limit      *int64
	Cursor     *string
	LocationID *string
	// One of: pending_payment, confirmed, completed, canceled, expired.
	Status        *string
	CreatedAfter  *string
	CreatedBefore *string
	UpdatedAfter  *string
	CustomerID    *string
	ExternalID    *string
}

func (p *OrdersListParams) query() url.Values {
	query := url.Values{}
	if p == nil {
		return query
	}
	setQuery(query, "limit", p.Limit)
	setQuery(query, "cursor", p.Cursor)
	setQuery(query, "location_id", p.LocationID)
	setQuery(query, "status", p.Status)
	setQuery(query, "created_after", p.CreatedAfter)
	setQuery(query, "created_before", p.CreatedBefore)
	setQuery(query, "updated_after", p.UpdatedAfter)
	setQuery(query, "customer_id", p.CustomerID)
	setQuery(query, "external_id", p.ExternalID)
	return query
}

func (p *OrdersListParams) setCursor(cursor *string) { p.Cursor = cursor }

// List calls GET /orders: list orders.
func (r *OrdersResource) List(ctx context.Context, params *OrdersListParams) (*OrderList, error) {
	var out OrderList
	if err := r.client.do(ctx, "GET", "/orders", params.query(), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Retrieve calls GET /orders/{id}: retrieve an order.
func (r *OrdersResource) Retrieve(ctx context.Context, id string) (*Order, error) {
	segment, err := pathID(id)
	if err != nil {
		return nil, err
	}
	var out Order
	if err := r.client.do(ctx, "GET", "/orders/"+segment, nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// OrdersCreateParams is the query of Orders.Create. A nil field is left out.
type OrdersCreateParams struct {
	LocationID *string
}

func (p *OrdersCreateParams) query() url.Values {
	query := url.Values{}
	if p == nil {
		return query
	}
	setQuery(query, "location_id", p.LocationID)
	return query
}

// Create calls POST /orders: create an order.
func (r *OrdersResource) Create(ctx context.Context, body *OrderCreate, params *OrdersCreateParams) (*Order, error) {
	var out Order
	if err := r.client.do(ctx, "POST", "/orders", params.query(), body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// OrdersRetrieveDeliveryOptionsParams is the query of
// Orders.RetrieveDeliveryOptions. A nil field is left out.
type OrdersRetrieveDeliveryOptionsParams struct {
	LocationID *string
	Date       *string
	ZoneID     *string
}

func (p *OrdersRetrieveDeliveryOptionsParams) query() url.Values {
	query := url.Values{}
	if p == nil {
		return query
	}
	setQuery(query, "location_id", p.LocationID)
	setQuery(query, "date", p.Date)
	setQuery(query, "zone_id", p.ZoneID)
	return query
}

// RetrieveDeliveryOptions calls GET /delivery-options: retrieve delivery
// options.
func (r *OrdersResource) RetrieveDeliveryOptions(ctx context.Context, params *OrdersRetrieveDeliveryOptionsParams) (*DeliveryOptions, error) {
	var out DeliveryOptions
	if err := r.client.do(ctx, "GET", "/delivery-options", params.query(), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Progress calls POST /orders/{id}/progress: move an order forward.
func (r *OrdersResource) Progress(ctx context.Context, id string, body *OrderProgress) (*Order, error) {
	segment, err := pathID(id)
	if err != nil {
		return nil, err
	}
	var out Order
	if err := r.client.do(ctx, "POST", "/orders/"+segment+"/progress", nil, body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Cancel calls POST /orders/{id}/cancel: cancel an order.
func (r *OrdersResource) Cancel(ctx context.Context, id string, body *OrderCancel) (*Order, error) {
	segment, err := pathID(id)
	if err != nil {
		return nil, err
	}
	var out Order
	if err := r.client.do(ctx, "POST", "/orders/"+segment+"/cancel", nil, body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Update calls PUT /orders/{id}: change an order.
func (r *OrdersResource) Update(ctx context.Context, id string, body *OrderUpdate) (*OrderChange, error) {
	segment, err := pathID(id)
	if err != nil {
		return nil, err
	}
	var out OrderChange
	if err := r.client.do(ctx, "PUT", "/orders/"+segment, nil, body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// RecordPayment calls POST /orders/{id}/payments: record a payment collected
// elsewhere.
func (r *OrdersResource) RecordPayment(ctx context.Context, id string, body *OrderPayment) (*Order, error) {
	segment, err := pathID(id)
	if err != nil {
		return nil, err
	}
	var out Order
	if err := r.client.do(ctx, "POST", "/orders/"+segment+"/payments", nil, body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// OrdersQuoteParams is the query of Orders.Quote. A nil field is left out.
type OrdersQuoteParams struct {
	LocationID *string
}

func (p *OrdersQuoteParams) query() url.Values {
	query := url.Values{}
	if p == nil {
		return query
	}
	setQuery(query, "location_id", p.LocationID)
	return query
}

// Quote calls POST /orders/quote: quote an order.
func (r *OrdersResource) Quote(ctx context.Context, body *OrderCreate, params *OrdersQuoteParams) (*OrderQuote, error) {
	var out OrderQuote
	if err := r.client.do(ctx, "POST", "/orders/quote", params.query(), body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// OrdersRetrieveSettingsParams is the query of Orders.RetrieveSettings. A nil
// field is left out.
type OrdersRetrieveSettingsParams struct {
	LocationID *string
}

func (p *OrdersRetrieveSettingsParams) query() url.Values {
	query := url.Values{}
	if p == nil {
		return query
	}
	setQuery(query, "location_id", p.LocationID)
	return query
}

// RetrieveSettings calls GET /order-settings: retrieve order settings.
func (r *OrdersResource) RetrieveSettings(ctx context.Context, params *OrdersRetrieveSettingsParams) (*OrderSettings, error) {
	var out OrderSettings
	if err := r.client.do(ctx, "GET", "/order-settings", params.query(), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Reschedule calls POST /orders/{id}/reschedule: reschedule an order.
func (r *OrdersResource) Reschedule(ctx context.Context, id string, body *OrderReschedule) (*Order, error) {
	segment, err := pathID(id)
	if err != nil {
		return nil, err
	}
	var out Order
	if err := r.client.do(ctx, "POST", "/orders/"+segment+"/reschedule", nil, body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Delay calls POST /orders/{id}/delay: announce a delay.
func (r *OrdersResource) Delay(ctx context.Context, id string, body *OrderDelay) (*Order, error) {
	segment, err := pathID(id)
	if err != nil {
		return nil, err
	}
	var out Order
	if err := r.client.do(ctx, "POST", "/orders/"+segment+"/delay", nil, body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// OrdersListQuotesParams is the query of Orders.ListQuotes. A nil field is left
// out.
type OrdersListQuotesParams struct {
	Limit        *int64
	Cursor       *string
	LocationID   *string
	CustomerID   *string
	CreatedAfter *string
}

func (p *OrdersListQuotesParams) query() url.Values {
	query := url.Values{}
	if p == nil {
		return query
	}
	setQuery(query, "limit", p.Limit)
	setQuery(query, "cursor", p.Cursor)
	setQuery(query, "location_id", p.LocationID)
	setQuery(query, "customer_id", p.CustomerID)
	setQuery(query, "created_after", p.CreatedAfter)
	return query
}

func (p *OrdersListQuotesParams) setCursor(cursor *string) { p.Cursor = cursor }

// ListQuotes calls GET /quotes: list quotes.
func (r *OrdersResource) ListQuotes(ctx context.Context, params *OrdersListQuotesParams) (*QuoteList, error) {
	var out QuoteList
	if err := r.client.do(ctx, "GET", "/quotes", params.query(), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// RetrieveQuote calls GET /quotes/{id}: retrieve a quote.
func (r *OrdersResource) RetrieveQuote(ctx context.Context, id string) (*Quote, error) {
	segment, err := pathID(id)
	if err != nil {
		return nil, err
	}
	var out Quote
	if err := r.client.do(ctx, "GET", "/quotes/"+segment, nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// BookingsResource is the bookings of the API: client.Bookings.
type BookingsResource struct{ client *Client }

// BookingsListParams is the query of Bookings.List. A nil field is left out.
type BookingsListParams struct {
	Limit      *int64
	Cursor     *string
	LocationID *string
	// One of: pending_payment, confirmed, completed, canceled, expired.
	Status         *string
	StartsAfter    *string
	StartsBefore   *string
	UpdatedAfter   *string
	CustomerID     *string
	ProfessionalID *string
	ServiceID      *string
	// One of: created_at, starts_at.
	Sort *string
}

func (p *BookingsListParams) query() url.Values {
	query := url.Values{}
	if p == nil {
		return query
	}
	setQuery(query, "limit", p.Limit)
	setQuery(query, "cursor", p.Cursor)
	setQuery(query, "location_id", p.LocationID)
	setQuery(query, "status", p.Status)
	setQuery(query, "starts_after", p.StartsAfter)
	setQuery(query, "starts_before", p.StartsBefore)
	setQuery(query, "updated_after", p.UpdatedAfter)
	setQuery(query, "customer_id", p.CustomerID)
	setQuery(query, "professional_id", p.ProfessionalID)
	setQuery(query, "service_id", p.ServiceID)
	setQuery(query, "sort", p.Sort)
	return query
}

func (p *BookingsListParams) setCursor(cursor *string) { p.Cursor = cursor }

// List calls GET /bookings: list bookings.
func (r *BookingsResource) List(ctx context.Context, params *BookingsListParams) (*BookingList, error) {
	var out BookingList
	if err := r.client.do(ctx, "GET", "/bookings", params.query(), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Retrieve calls GET /bookings/{id}: retrieve a booking.
func (r *BookingsResource) Retrieve(ctx context.Context, id string) (*Booking, error) {
	segment, err := pathID(id)
	if err != nil {
		return nil, err
	}
	var out Booking
	if err := r.client.do(ctx, "GET", "/bookings/"+segment, nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// BookingsCreateParams is the query of Bookings.Create. A nil field is left
// out.
type BookingsCreateParams struct {
	LocationID *string
}

func (p *BookingsCreateParams) query() url.Values {
	query := url.Values{}
	if p == nil {
		return query
	}
	setQuery(query, "location_id", p.LocationID)
	return query
}

// Create calls POST /bookings: create a booking.
func (r *BookingsResource) Create(ctx context.Context, body *BookingCreate, params *BookingsCreateParams) (*Booking, error) {
	var out Booking
	if err := r.client.do(ctx, "POST", "/bookings", params.query(), body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Cancel calls POST /bookings/{id}/cancel: cancel a booking.
func (r *BookingsResource) Cancel(ctx context.Context, id string, body *BookingCancel) (*Booking, error) {
	segment, err := pathID(id)
	if err != nil {
		return nil, err
	}
	var out Booking
	if err := r.client.do(ctx, "POST", "/bookings/"+segment+"/cancel", nil, body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// BookingsCreateGroupParams is the query of Bookings.CreateGroup. A nil field
// is left out.
type BookingsCreateGroupParams struct {
	LocationID *string
}

func (p *BookingsCreateGroupParams) query() url.Values {
	query := url.Values{}
	if p == nil {
		return query
	}
	setQuery(query, "location_id", p.LocationID)
	return query
}

// CreateGroup calls POST /booking-groups: create several bookings.
func (r *BookingsResource) CreateGroup(ctx context.Context, body *BookingGroupCreate, params *BookingsCreateGroupParams) (*BookingGroup, error) {
	var out BookingGroup
	if err := r.client.do(ctx, "POST", "/booking-groups", params.query(), body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// PreviewRepeat calls POST /bookings/{id}/repeat/preview: preview repeating a
// booking.
func (r *BookingsResource) PreviewRepeat(ctx context.Context, id string, body *BookingRepeatPreviewCreate) (*BookingRepeatPreview, error) {
	segment, err := pathID(id)
	if err != nil {
		return nil, err
	}
	var out BookingRepeatPreview
	if err := r.client.do(ctx, "POST", "/bookings/"+segment+"/repeat/preview", nil, body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Repeat calls POST /bookings/{id}/repeat: repeat a booking.
func (r *BookingsResource) Repeat(ctx context.Context, id string, body *BookingRepeatCreate) (*BookingRepeat, error) {
	segment, err := pathID(id)
	if err != nil {
		return nil, err
	}
	var out BookingRepeat
	if err := r.client.do(ctx, "POST", "/bookings/"+segment+"/repeat", nil, body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Reschedule calls POST /bookings/{id}/reschedule: reschedule a booking.
func (r *BookingsResource) Reschedule(ctx context.Context, id string, body *BookingReschedule) (*Booking, error) {
	segment, err := pathID(id)
	if err != nil {
		return nil, err
	}
	var out Booking
	if err := r.client.do(ctx, "POST", "/bookings/"+segment+"/reschedule", nil, body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// RetrieveRentalExtension calls GET /bookings/{id}/extension: retrieve how long
// a rental can be kept.
func (r *BookingsResource) RetrieveRentalExtension(ctx context.Context, id string) (*RentalExtension, error) {
	segment, err := pathID(id)
	if err != nil {
		return nil, err
	}
	var out RentalExtension
	if err := r.client.do(ctx, "GET", "/bookings/"+segment+"/extension", nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// ExtendRental calls POST /bookings/{id}/extend: extend a rental.
func (r *BookingsResource) ExtendRental(ctx context.Context, id string, body *RentalExtend) (*Booking, error) {
	segment, err := pathID(id)
	if err != nil {
		return nil, err
	}
	var out Booking
	if err := r.client.do(ctx, "POST", "/bookings/"+segment+"/extend", nil, body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// MarkAttendance calls POST /bookings/{id}/attendance: mark a booking's
// attendance.
func (r *BookingsResource) MarkAttendance(ctx context.Context, id string, body *BookingAttendance) (*Booking, error) {
	segment, err := pathID(id)
	if err != nil {
		return nil, err
	}
	var out Booking
	if err := r.client.do(ctx, "POST", "/bookings/"+segment+"/attendance", nil, body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// BookingsRetrieveSettingsParams is the query of Bookings.RetrieveSettings. A
// nil field is left out.
type BookingsRetrieveSettingsParams struct {
	LocationID *string
}

func (p *BookingsRetrieveSettingsParams) query() url.Values {
	query := url.Values{}
	if p == nil {
		return query
	}
	setQuery(query, "location_id", p.LocationID)
	return query
}

// RetrieveSettings calls GET /booking-settings: retrieve the booking rules.
func (r *BookingsResource) RetrieveSettings(ctx context.Context, params *BookingsRetrieveSettingsParams) (*BookingSettings, error) {
	var out BookingSettings
	if err := r.client.do(ctx, "GET", "/booking-settings", params.query(), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// BookingsListBlocksParams is the query of Bookings.ListBlocks. A nil field is
// left out.
type BookingsListBlocksParams struct {
	Limit          *int64
	Cursor         *string
	LocationID     *string
	EndsAfter      *string
	StartsBefore   *string
	ProfessionalID *string
	ResourceID     *string
}

func (p *BookingsListBlocksParams) query() url.Values {
	query := url.Values{}
	if p == nil {
		return query
	}
	setQuery(query, "limit", p.Limit)
	setQuery(query, "cursor", p.Cursor)
	setQuery(query, "location_id", p.LocationID)
	setQuery(query, "ends_after", p.EndsAfter)
	setQuery(query, "starts_before", p.StartsBefore)
	setQuery(query, "professional_id", p.ProfessionalID)
	setQuery(query, "resource_id", p.ResourceID)
	return query
}

func (p *BookingsListBlocksParams) setCursor(cursor *string) { p.Cursor = cursor }

// ListBlocks calls GET /blocks: list blocks.
func (r *BookingsResource) ListBlocks(ctx context.Context, params *BookingsListBlocksParams) (*BlockList, error) {
	var out BlockList
	if err := r.client.do(ctx, "GET", "/blocks", params.query(), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// BookingsCreateBlockParams is the query of Bookings.CreateBlock. A nil field
// is left out.
type BookingsCreateBlockParams struct {
	LocationID *string
}

func (p *BookingsCreateBlockParams) query() url.Values {
	query := url.Values{}
	if p == nil {
		return query
	}
	setQuery(query, "location_id", p.LocationID)
	return query
}

// CreateBlock calls POST /blocks: create a block.
func (r *BookingsResource) CreateBlock(ctx context.Context, body *BlockCreate, params *BookingsCreateBlockParams) (*Block, error) {
	var out Block
	if err := r.client.do(ctx, "POST", "/blocks", params.query(), body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// DeleteBlock calls POST /blocks/{id}/delete: delete a block.
func (r *BookingsResource) DeleteBlock(ctx context.Context, id string, body *DeleteBlockBody) (*BlockDeleted, error) {
	segment, err := pathID(id)
	if err != nil {
		return nil, err
	}
	var out BlockDeleted
	if err := r.client.do(ctx, "POST", "/blocks/"+segment+"/delete", nil, body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// BookingsListHoursChangesParams is the query of Bookings.ListHoursChanges. A
// nil field is left out.
type BookingsListHoursChangesParams struct {
	Limit          *int64
	Cursor         *string
	LocationID     *string
	ProfessionalID *string
}

func (p *BookingsListHoursChangesParams) query() url.Values {
	query := url.Values{}
	if p == nil {
		return query
	}
	setQuery(query, "limit", p.Limit)
	setQuery(query, "cursor", p.Cursor)
	setQuery(query, "location_id", p.LocationID)
	setQuery(query, "professional_id", p.ProfessionalID)
	return query
}

func (p *BookingsListHoursChangesParams) setCursor(cursor *string) { p.Cursor = cursor }

// ListHoursChanges calls GET /hours-changes: list hours changes.
func (r *BookingsResource) ListHoursChanges(ctx context.Context, params *BookingsListHoursChangesParams) (*HoursChangeList, error) {
	var out HoursChangeList
	if err := r.client.do(ctx, "GET", "/hours-changes", params.query(), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// BookingsCreateHoursChangeParams is the query of Bookings.CreateHoursChange. A
// nil field is left out.
type BookingsCreateHoursChangeParams struct {
	LocationID *string
}

func (p *BookingsCreateHoursChangeParams) query() url.Values {
	query := url.Values{}
	if p == nil {
		return query
	}
	setQuery(query, "location_id", p.LocationID)
	return query
}

// CreateHoursChange calls POST /hours-changes: create an hours change.
func (r *BookingsResource) CreateHoursChange(ctx context.Context, body *HoursChangeCreate, params *BookingsCreateHoursChangeParams) (*HoursChange, error) {
	var out HoursChange
	if err := r.client.do(ctx, "POST", "/hours-changes", params.query(), body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// DeleteHoursChange calls POST /hours-changes/{id}/delete: delete an hours
// change.
func (r *BookingsResource) DeleteHoursChange(ctx context.Context, id string, body *DeleteHoursChangeBody) (*HoursChangeDeleted, error) {
	segment, err := pathID(id)
	if err != nil {
		return nil, err
	}
	var out HoursChangeDeleted
	if err := r.client.do(ctx, "POST", "/hours-changes/"+segment+"/delete", nil, body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// BookingsListServicesParams is the query of Bookings.ListServices. A nil field
// is left out.
type BookingsListServicesParams struct {
	Limit      *int64
	Cursor     *string
	LocationID *string
}

func (p *BookingsListServicesParams) query() url.Values {
	query := url.Values{}
	if p == nil {
		return query
	}
	setQuery(query, "limit", p.Limit)
	setQuery(query, "cursor", p.Cursor)
	setQuery(query, "location_id", p.LocationID)
	return query
}

func (p *BookingsListServicesParams) setCursor(cursor *string) { p.Cursor = cursor }

// ListServices calls GET /services: list services.
func (r *BookingsResource) ListServices(ctx context.Context, params *BookingsListServicesParams) (*ServiceList, error) {
	var out ServiceList
	if err := r.client.do(ctx, "GET", "/services", params.query(), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// RetrieveService calls GET /services/{id}: retrieve a service.
func (r *BookingsResource) RetrieveService(ctx context.Context, id string) (*Service, error) {
	segment, err := pathID(id)
	if err != nil {
		return nil, err
	}
	var out Service
	if err := r.client.do(ctx, "GET", "/services/"+segment, nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// BookingsSyncServicesParams is the query of Bookings.SyncServices. A nil field
// is left out.
type BookingsSyncServicesParams struct {
	LocationID *string
}

func (p *BookingsSyncServicesParams) query() url.Values {
	query := url.Values{}
	if p == nil {
		return query
	}
	setQuery(query, "location_id", p.LocationID)
	return query
}

// SyncServices calls POST /services/batch: sync services.
func (r *BookingsResource) SyncServices(ctx context.Context, body *ServiceSyncRequest, params *BookingsSyncServicesParams) (*ServiceSync, error) {
	var out ServiceSync
	if err := r.client.do(ctx, "POST", "/services/batch", params.query(), body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// BookingsRetrieveServiceAvailabilityParams is the query of
// Bookings.RetrieveServiceAvailability. A nil field is left out.
type BookingsRetrieveServiceAvailabilityParams struct {
	Date           *string
	DateFrom       *string
	DateTo         *string
	ProfessionalID *string
	StayUnits      *int64
	// One of: day, night, week, half_month, month.
	StayUnit *string
}

func (p *BookingsRetrieveServiceAvailabilityParams) query() url.Values {
	query := url.Values{}
	if p == nil {
		return query
	}
	setQuery(query, "date", p.Date)
	setQuery(query, "date_from", p.DateFrom)
	setQuery(query, "date_to", p.DateTo)
	setQuery(query, "professional_id", p.ProfessionalID)
	setQuery(query, "stay_units", p.StayUnits)
	setQuery(query, "stay_unit", p.StayUnit)
	return query
}

// RetrieveServiceAvailability calls GET /services/{id}/availability: retrieve a
// service's free times.
func (r *BookingsResource) RetrieveServiceAvailability(ctx context.Context, id string, params *BookingsRetrieveServiceAvailabilityParams) (*Availability, error) {
	segment, err := pathID(id)
	if err != nil {
		return nil, err
	}
	var out Availability
	if err := r.client.do(ctx, "GET", "/services/"+segment+"/availability", params.query(), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// BookingsListProfessionalsParams is the query of Bookings.ListProfessionals. A
// nil field is left out.
type BookingsListProfessionalsParams struct {
	Limit      *int64
	Cursor     *string
	LocationID *string
}

func (p *BookingsListProfessionalsParams) query() url.Values {
	query := url.Values{}
	if p == nil {
		return query
	}
	setQuery(query, "limit", p.Limit)
	setQuery(query, "cursor", p.Cursor)
	setQuery(query, "location_id", p.LocationID)
	return query
}

func (p *BookingsListProfessionalsParams) setCursor(cursor *string) { p.Cursor = cursor }

// ListProfessionals calls GET /professionals: list professionals.
func (r *BookingsResource) ListProfessionals(ctx context.Context, params *BookingsListProfessionalsParams) (*ProfessionalList, error) {
	var out ProfessionalList
	if err := r.client.do(ctx, "GET", "/professionals", params.query(), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// RetrieveProfessional calls GET /professionals/{id}: retrieve a professional.
func (r *BookingsResource) RetrieveProfessional(ctx context.Context, id string) (*Professional, error) {
	segment, err := pathID(id)
	if err != nil {
		return nil, err
	}
	var out Professional
	if err := r.client.do(ctx, "GET", "/professionals/"+segment, nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// RecordPayment calls POST /bookings/{id}/payments: record a booking's payment
// collected elsewhere.
func (r *BookingsResource) RecordPayment(ctx context.Context, id string, body *BookingPayment) (*Booking, error) {
	segment, err := pathID(id)
	if err != nil {
		return nil, err
	}
	var out Booking
	if err := r.client.do(ctx, "POST", "/bookings/"+segment+"/payments", nil, body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// ClassesResource is the classes of the API: client.Classes.
type ClassesResource struct{ client *Client }

// ClassesListParams is the query of Classes.List. A nil field is left out.
type ClassesListParams struct {
	Limit      *int64
	Cursor     *string
	LocationID *string
	// One of: scheduled, canceled.
	Status       *string
	StartsAfter  *string
	StartsBefore *string
}

func (p *ClassesListParams) query() url.Values {
	query := url.Values{}
	if p == nil {
		return query
	}
	setQuery(query, "limit", p.Limit)
	setQuery(query, "cursor", p.Cursor)
	setQuery(query, "location_id", p.LocationID)
	setQuery(query, "status", p.Status)
	setQuery(query, "starts_after", p.StartsAfter)
	setQuery(query, "starts_before", p.StartsBefore)
	return query
}

func (p *ClassesListParams) setCursor(cursor *string) { p.Cursor = cursor }

// List calls GET /classes: list classes.
func (r *ClassesResource) List(ctx context.Context, params *ClassesListParams) (*ClassList, error) {
	var out ClassList
	if err := r.client.do(ctx, "GET", "/classes", params.query(), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Retrieve calls GET /classes/{id}: retrieve a class.
func (r *ClassesResource) Retrieve(ctx context.Context, id string) (*ClassSession, error) {
	segment, err := pathID(id)
	if err != nil {
		return nil, err
	}
	var out ClassSession
	if err := r.client.do(ctx, "GET", "/classes/"+segment, nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Cancel calls POST /classes/{id}/cancel: cancel a class.
func (r *ClassesResource) Cancel(ctx context.Context, id string, body *ClassCancel) (*ClassSession, error) {
	segment, err := pathID(id)
	if err != nil {
		return nil, err
	}
	var out ClassSession
	if err := r.client.do(ctx, "POST", "/classes/"+segment+"/cancel", nil, body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// ClassesListServicesParams is the query of Classes.ListServices. A nil field
// is left out.
type ClassesListServicesParams struct {
	Limit      *int64
	Cursor     *string
	LocationID *string
}

func (p *ClassesListServicesParams) query() url.Values {
	query := url.Values{}
	if p == nil {
		return query
	}
	setQuery(query, "limit", p.Limit)
	setQuery(query, "cursor", p.Cursor)
	setQuery(query, "location_id", p.LocationID)
	return query
}

func (p *ClassesListServicesParams) setCursor(cursor *string) { p.Cursor = cursor }

// ListServices calls GET /class-services: list class services.
func (r *ClassesResource) ListServices(ctx context.Context, params *ClassesListServicesParams) (*ClassServiceList, error) {
	var out ClassServiceList
	if err := r.client.do(ctx, "GET", "/class-services", params.query(), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// ClassesListSchedulesParams is the query of Classes.ListSchedules. A nil field
// is left out.
type ClassesListSchedulesParams struct {
	Limit      *int64
	Cursor     *string
	LocationID *string
	ServiceID  *string
}

func (p *ClassesListSchedulesParams) query() url.Values {
	query := url.Values{}
	if p == nil {
		return query
	}
	setQuery(query, "limit", p.Limit)
	setQuery(query, "cursor", p.Cursor)
	setQuery(query, "location_id", p.LocationID)
	setQuery(query, "service_id", p.ServiceID)
	return query
}

func (p *ClassesListSchedulesParams) setCursor(cursor *string) { p.Cursor = cursor }

// ListSchedules calls GET /class-schedules: list class schedules.
func (r *ClassesResource) ListSchedules(ctx context.Context, params *ClassesListSchedulesParams) (*ClassScheduleList, error) {
	var out ClassScheduleList
	if err := r.client.do(ctx, "GET", "/class-schedules", params.query(), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// EnrollmentsResource is the enrollments of the API: client.Enrollments.
type EnrollmentsResource struct{ client *Client }

// EnrollmentsListParams is the query of Enrollments.List. A nil field is left
// out.
type EnrollmentsListParams struct {
	Limit          *int64
	Cursor         *string
	LocationID     *string
	ClassSessionID *string
	// One of: enrolled, waitlisted, canceled.
	Status       *string
	CustomerID   *string
	StartsAfter  *string
	StartsBefore *string
}

func (p *EnrollmentsListParams) query() url.Values {
	query := url.Values{}
	if p == nil {
		return query
	}
	setQuery(query, "limit", p.Limit)
	setQuery(query, "cursor", p.Cursor)
	setQuery(query, "location_id", p.LocationID)
	setQuery(query, "class_session_id", p.ClassSessionID)
	setQuery(query, "status", p.Status)
	setQuery(query, "customer_id", p.CustomerID)
	setQuery(query, "starts_after", p.StartsAfter)
	setQuery(query, "starts_before", p.StartsBefore)
	return query
}

func (p *EnrollmentsListParams) setCursor(cursor *string) { p.Cursor = cursor }

// List calls GET /enrollments: list enrollments.
func (r *EnrollmentsResource) List(ctx context.Context, params *EnrollmentsListParams) (*EnrollmentList, error) {
	var out EnrollmentList
	if err := r.client.do(ctx, "GET", "/enrollments", params.query(), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Retrieve calls GET /enrollments/{id}: retrieve an enrollment.
func (r *EnrollmentsResource) Retrieve(ctx context.Context, id string) (*Enrollment, error) {
	segment, err := pathID(id)
	if err != nil {
		return nil, err
	}
	var out Enrollment
	if err := r.client.do(ctx, "GET", "/enrollments/"+segment, nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Create calls POST /enrollments: create an enrollment.
func (r *EnrollmentsResource) Create(ctx context.Context, body *EnrollmentCreate) (*Enrollment, error) {
	var out Enrollment
	if err := r.client.do(ctx, "POST", "/enrollments", nil, body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Cancel calls POST /enrollments/{id}/cancel: cancel an enrollment.
func (r *EnrollmentsResource) Cancel(ctx context.Context, id string, body *EnrollmentCancel) (*Enrollment, error) {
	segment, err := pathID(id)
	if err != nil {
		return nil, err
	}
	var out Enrollment
	if err := r.client.do(ctx, "POST", "/enrollments/"+segment+"/cancel", nil, body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// MarkAttendance calls POST /enrollments/{id}/attendance: mark attendance.
func (r *EnrollmentsResource) MarkAttendance(ctx context.Context, id string, body *EnrollmentAttendance) (*Enrollment, error) {
	segment, err := pathID(id)
	if err != nil {
		return nil, err
	}
	var out Enrollment
	if err := r.client.do(ctx, "POST", "/enrollments/"+segment+"/attendance", nil, body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Move calls POST /enrollments/{id}/move: move an enrollment.
func (r *EnrollmentsResource) Move(ctx context.Context, id string, body *EnrollmentMove) (*Enrollment, error) {
	segment, err := pathID(id)
	if err != nil {
		return nil, err
	}
	var out Enrollment
	if err := r.client.do(ctx, "POST", "/enrollments/"+segment+"/move", nil, body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// RecordPayment calls POST /enrollments/{id}/payments: record an enrollment's
// payment collected elsewhere.
func (r *EnrollmentsResource) RecordPayment(ctx context.Context, id string, body *EnrollmentPayment) (*Enrollment, error) {
	segment, err := pathID(id)
	if err != nil {
		return nil, err
	}
	var out Enrollment
	if err := r.client.do(ctx, "POST", "/enrollments/"+segment+"/payments", nil, body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// MembershipsResource is the memberships of the API: client.Memberships.
type MembershipsResource struct{ client *Client }

// MembershipsListPlansParams is the query of Memberships.ListPlans. A nil field
// is left out.
type MembershipsListPlansParams struct {
	Limit      *int64
	Cursor     *string
	LocationID *string
}

func (p *MembershipsListPlansParams) query() url.Values {
	query := url.Values{}
	if p == nil {
		return query
	}
	setQuery(query, "limit", p.Limit)
	setQuery(query, "cursor", p.Cursor)
	setQuery(query, "location_id", p.LocationID)
	return query
}

func (p *MembershipsListPlansParams) setCursor(cursor *string) { p.Cursor = cursor }

// ListPlans calls GET /membership-plans: list membership plans.
func (r *MembershipsResource) ListPlans(ctx context.Context, params *MembershipsListPlansParams) (*MembershipPlanList, error) {
	var out MembershipPlanList
	if err := r.client.do(ctx, "GET", "/membership-plans", params.query(), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// MembershipsListParams is the query of Memberships.List. A nil field is left
// out.
type MembershipsListParams struct {
	Limit      *int64
	Cursor     *string
	LocationID *string
	// One of: active, past_due, paused, canceled, expired.
	Status     *string
	CustomerID *string
}

func (p *MembershipsListParams) query() url.Values {
	query := url.Values{}
	if p == nil {
		return query
	}
	setQuery(query, "limit", p.Limit)
	setQuery(query, "cursor", p.Cursor)
	setQuery(query, "location_id", p.LocationID)
	setQuery(query, "status", p.Status)
	setQuery(query, "customer_id", p.CustomerID)
	return query
}

func (p *MembershipsListParams) setCursor(cursor *string) { p.Cursor = cursor }

// List calls GET /memberships: list memberships.
func (r *MembershipsResource) List(ctx context.Context, params *MembershipsListParams) (*MembershipList, error) {
	var out MembershipList
	if err := r.client.do(ctx, "GET", "/memberships", params.query(), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Retrieve calls GET /memberships/{id}: retrieve a membership.
func (r *MembershipsResource) Retrieve(ctx context.Context, id string) (*Membership, error) {
	segment, err := pathID(id)
	if err != nil {
		return nil, err
	}
	var out Membership
	if err := r.client.do(ctx, "GET", "/memberships/"+segment, nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// MembershipsCreateParams is the query of Memberships.Create. A nil field is
// left out.
type MembershipsCreateParams struct {
	LocationID *string
}

func (p *MembershipsCreateParams) query() url.Values {
	query := url.Values{}
	if p == nil {
		return query
	}
	setQuery(query, "location_id", p.LocationID)
	return query
}

// Create calls POST /memberships: create a membership.
func (r *MembershipsResource) Create(ctx context.Context, body *MembershipCreate, params *MembershipsCreateParams) (*Membership, error) {
	var out Membership
	if err := r.client.do(ctx, "POST", "/memberships", params.query(), body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Cancel calls POST /memberships/{id}/cancel: cancel a membership.
func (r *MembershipsResource) Cancel(ctx context.Context, id string, body *MembershipCancel) (*Membership, error) {
	segment, err := pathID(id)
	if err != nil {
		return nil, err
	}
	var out Membership
	if err := r.client.do(ctx, "POST", "/memberships/"+segment+"/cancel", nil, body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Pause calls POST /memberships/{id}/pause: pause a membership.
func (r *MembershipsResource) Pause(ctx context.Context, id string, body *MembershipPause) (*Membership, error) {
	segment, err := pathID(id)
	if err != nil {
		return nil, err
	}
	var out Membership
	if err := r.client.do(ctx, "POST", "/memberships/"+segment+"/pause", nil, body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Resume calls POST /memberships/{id}/resume: resume a membership.
func (r *MembershipsResource) Resume(ctx context.Context, id string, body *ResumeMembershipBody) (*Membership, error) {
	segment, err := pathID(id)
	if err != nil {
		return nil, err
	}
	var out Membership
	if err := r.client.do(ctx, "POST", "/memberships/"+segment+"/resume", nil, body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Renew calls POST /memberships/{id}/renew: renew a membership.
func (r *MembershipsResource) Renew(ctx context.Context, id string, body *MembershipRenew) (*Membership, error) {
	segment, err := pathID(id)
	if err != nil {
		return nil, err
	}
	var out Membership
	if err := r.client.do(ctx, "POST", "/memberships/"+segment+"/renew", nil, body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// SetSchedule calls PUT /memberships/{id}/schedule: set a member's schedule.
func (r *MembershipsResource) SetSchedule(ctx context.Context, id string, body *MembershipSchedule) (*Membership, error) {
	segment, err := pathID(id)
	if err != nil {
		return nil, err
	}
	var out Membership
	if err := r.client.do(ctx, "PUT", "/memberships/"+segment+"/schedule", nil, body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// AdjustBenefit calls POST /memberships/{id}/benefit-usage: set the uses of a
// benefit.
func (r *MembershipsResource) AdjustBenefit(ctx context.Context, id string, body *MembershipBenefitAdjust) (*Membership, error) {
	segment, err := pathID(id)
	if err != nil {
		return nil, err
	}
	var out Membership
	if err := r.client.do(ctx, "POST", "/memberships/"+segment+"/benefit-usage", nil, body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// MembershipsListCouponsParams is the query of Memberships.ListCoupons. A nil
// field is left out.
type MembershipsListCouponsParams struct {
	Limit      *int64
	Cursor     *string
	LocationID *string
}

func (p *MembershipsListCouponsParams) query() url.Values {
	query := url.Values{}
	if p == nil {
		return query
	}
	setQuery(query, "limit", p.Limit)
	setQuery(query, "cursor", p.Cursor)
	setQuery(query, "location_id", p.LocationID)
	return query
}

func (p *MembershipsListCouponsParams) setCursor(cursor *string) { p.Cursor = cursor }

// ListCoupons calls GET /membership-coupons: list membership coupons.
func (r *MembershipsResource) ListCoupons(ctx context.Context, params *MembershipsListCouponsParams) (*MembershipCouponList, error) {
	var out MembershipCouponList
	if err := r.client.do(ctx, "GET", "/membership-coupons", params.query(), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// RetrieveCoupon calls GET /memberships/{id}/coupon: retrieve a member's
// coupon.
func (r *MembershipsResource) RetrieveCoupon(ctx context.Context, id string) (*MembershipCouponState, error) {
	segment, err := pathID(id)
	if err != nil {
		return nil, err
	}
	var out MembershipCouponState
	if err := r.client.do(ctx, "GET", "/memberships/"+segment+"/coupon", nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// PreviewCoupon calls POST /memberships/{id}/coupon/preview: preview a member's
// coupon.
func (r *MembershipsResource) PreviewCoupon(ctx context.Context, id string, body *MembershipCouponPreviewRequest) (*MembershipCouponPreview, error) {
	segment, err := pathID(id)
	if err != nil {
		return nil, err
	}
	var out MembershipCouponPreview
	if err := r.client.do(ctx, "POST", "/memberships/"+segment+"/coupon/preview", nil, body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// SetCoupon calls PUT /memberships/{id}/coupon: set a member's coupon.
func (r *MembershipsResource) SetCoupon(ctx context.Context, id string, body *MembershipCouponSet) (*MembershipCouponState, error) {
	segment, err := pathID(id)
	if err != nil {
		return nil, err
	}
	var out MembershipCouponState
	if err := r.client.do(ctx, "PUT", "/memberships/"+segment+"/coupon", nil, body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// AccessResource is the access of the API: client.Access.
type AccessResource struct{ client *Client }

// AccessCheckParams is the query of Access.Check. A nil field is left out.
type AccessCheckParams struct {
	LocationID *string
}

func (p *AccessCheckParams) query() url.Values {
	query := url.Values{}
	if p == nil {
		return query
	}
	setQuery(query, "location_id", p.LocationID)
	return query
}

// Check calls POST /access-checks: check access.
func (r *AccessResource) Check(ctx context.Context, body *AccessCheckCreate, params *AccessCheckParams) (*AccessCheck, error) {
	var out AccessCheck
	if err := r.client.do(ctx, "POST", "/access-checks", params.query(), body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// CreateCheckIn calls POST /check-ins: create a check-in.
func (r *AccessResource) CreateCheckIn(ctx context.Context, body *CheckInCreate) (*CheckIn, error) {
	var out CheckIn
	if err := r.client.do(ctx, "POST", "/check-ins", nil, body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// AccessListCheckInsParams is the query of Access.ListCheckIns. A nil field is
// left out.
type AccessListCheckInsParams struct {
	Limit           *int64
	Cursor          *string
	LocationID      *string
	CustomerID      *string
	CheckedInAfter  *string
	CheckedInBefore *string
}

func (p *AccessListCheckInsParams) query() url.Values {
	query := url.Values{}
	if p == nil {
		return query
	}
	setQuery(query, "limit", p.Limit)
	setQuery(query, "cursor", p.Cursor)
	setQuery(query, "location_id", p.LocationID)
	setQuery(query, "customer_id", p.CustomerID)
	setQuery(query, "checked_in_after", p.CheckedInAfter)
	setQuery(query, "checked_in_before", p.CheckedInBefore)
	return query
}

func (p *AccessListCheckInsParams) setCursor(cursor *string) { p.Cursor = cursor }

// ListCheckIns calls GET /check-ins: list check-ins.
func (r *AccessResource) ListCheckIns(ctx context.Context, params *AccessListCheckInsParams) (*CheckInList, error) {
	var out CheckInList
	if err := r.client.do(ctx, "GET", "/check-ins", params.query(), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// PaymentsResource is the payments of the API: client.Payments.
type PaymentsResource struct{ client *Client }

// PaymentsListParams is the query of Payments.List. A nil field is left out.
type PaymentsListParams struct {
	Limit      *int64
	Cursor     *string
	LocationID *string
	// One of: pending, pending_review, paid, refund_processing, refunded,
	// disputed, failed, canceled, expired.
	Status *string
	// One of: cash, bank_transfer, card, other.
	Method             *string
	PaidAfter          *string
	PaidBefore         *string
	OrderID            *string
	BookingID          *string
	EnrollmentID       *string
	MembershipID       *string
	WorkOrderID        *string
	TableReservationID *string
	CustomerID         *string
}

func (p *PaymentsListParams) query() url.Values {
	query := url.Values{}
	if p == nil {
		return query
	}
	setQuery(query, "limit", p.Limit)
	setQuery(query, "cursor", p.Cursor)
	setQuery(query, "location_id", p.LocationID)
	setQuery(query, "status", p.Status)
	setQuery(query, "method", p.Method)
	setQuery(query, "paid_after", p.PaidAfter)
	setQuery(query, "paid_before", p.PaidBefore)
	setQuery(query, "order_id", p.OrderID)
	setQuery(query, "booking_id", p.BookingID)
	setQuery(query, "enrollment_id", p.EnrollmentID)
	setQuery(query, "membership_id", p.MembershipID)
	setQuery(query, "work_order_id", p.WorkOrderID)
	setQuery(query, "table_reservation_id", p.TableReservationID)
	setQuery(query, "customer_id", p.CustomerID)
	return query
}

func (p *PaymentsListParams) setCursor(cursor *string) { p.Cursor = cursor }

// List calls GET /payments: list payments.
func (r *PaymentsResource) List(ctx context.Context, params *PaymentsListParams) (*PaymentList, error) {
	var out PaymentList
	if err := r.client.do(ctx, "GET", "/payments", params.query(), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Retrieve calls GET /payments/{id}: retrieve a payment.
func (r *PaymentsResource) Retrieve(ctx context.Context, id string) (*Payment, error) {
	segment, err := pathID(id)
	if err != nil {
		return nil, err
	}
	var out Payment
	if err := r.client.do(ctx, "GET", "/payments/"+segment, nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// CreateRequest calls POST /payment-requests: ask a customer to pay.
func (r *PaymentsResource) CreateRequest(ctx context.Context, body *PaymentRequest) (*Payment, error) {
	var out Payment
	if err := r.client.do(ctx, "POST", "/payment-requests", nil, body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Void calls POST /payments/{id}/void: annul a recorded payment.
func (r *PaymentsResource) Void(ctx context.Context, id string, body *PaymentVoid) (*Payment, error) {
	segment, err := pathID(id)
	if err != nil {
		return nil, err
	}
	var out Payment
	if err := r.client.do(ctx, "POST", "/payments/"+segment+"/void", nil, body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Confirm calls POST /payments/{id}/confirm: confirm a transfer.
func (r *PaymentsResource) Confirm(ctx context.Context, id string, body *PaymentConfirm) (*Payment, error) {
	segment, err := pathID(id)
	if err != nil {
		return nil, err
	}
	var out Payment
	if err := r.client.do(ctx, "POST", "/payments/"+segment+"/confirm", nil, body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Reject calls POST /payments/{id}/reject: reject a reported transfer.
func (r *PaymentsResource) Reject(ctx context.Context, id string, body *PaymentReject) (*Payment, error) {
	segment, err := pathID(id)
	if err != nil {
		return nil, err
	}
	var out Payment
	if err := r.client.do(ctx, "POST", "/payments/"+segment+"/reject", nil, body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// CancelRequest calls POST /payment-requests/{id}/cancel: close a payment link.
func (r *PaymentsResource) CancelRequest(ctx context.Context, id string, body *CancelPaymentRequestBody) (*Payment, error) {
	segment, err := pathID(id)
	if err != nil {
		return nil, err
	}
	var out Payment
	if err := r.client.do(ctx, "POST", "/payment-requests/"+segment+"/cancel", nil, body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// StartLiveCharge calls POST /live-charges: charge while the buyer waits.
func (r *PaymentsResource) StartLiveCharge(ctx context.Context, body *LiveChargeCreate) (*LiveCharge, error) {
	var out LiveCharge
	if err := r.client.do(ctx, "POST", "/live-charges", nil, body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// RetrieveLiveCharge calls GET /live-charges/{id}: retrieve a live charge.
func (r *PaymentsResource) RetrieveLiveCharge(ctx context.Context, id string) (*LiveCharge, error) {
	segment, err := pathID(id)
	if err != nil {
		return nil, err
	}
	var out LiveCharge
	if err := r.client.do(ctx, "GET", "/live-charges/"+segment, nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// CancelLiveCharge calls POST /live-charges/{id}/cancel: call off a live
// charge.
func (r *PaymentsResource) CancelLiveCharge(ctx context.Context, id string, body *CancelLiveChargeBody) (*LiveCharge, error) {
	segment, err := pathID(id)
	if err != nil {
		return nil, err
	}
	var out LiveCharge
	if err := r.client.do(ctx, "POST", "/live-charges/"+segment+"/cancel", nil, body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Refund calls POST /payments/{id}/refunds: refund a payment.
func (r *PaymentsResource) Refund(ctx context.Context, id string, body *RefundCreate) (*Refund, error) {
	segment, err := pathID(id)
	if err != nil {
		return nil, err
	}
	var out Refund
	if err := r.client.do(ctx, "POST", "/payments/"+segment+"/refunds", nil, body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// PaymentsListCashShiftsParams is the query of Payments.ListCashShifts. A nil
// field is left out.
type PaymentsListCashShiftsParams struct {
	Limit      *int64
	Cursor     *string
	LocationID *string
}

func (p *PaymentsListCashShiftsParams) query() url.Values {
	query := url.Values{}
	if p == nil {
		return query
	}
	setQuery(query, "limit", p.Limit)
	setQuery(query, "cursor", p.Cursor)
	setQuery(query, "location_id", p.LocationID)
	return query
}

func (p *PaymentsListCashShiftsParams) setCursor(cursor *string) { p.Cursor = cursor }

// ListCashShifts calls GET /cash-shifts: list till shifts.
func (r *PaymentsResource) ListCashShifts(ctx context.Context, params *PaymentsListCashShiftsParams) (*CashShiftList, error) {
	var out CashShiftList
	if err := r.client.do(ctx, "GET", "/cash-shifts", params.query(), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// PaymentsRetrieveCashShiftParams is the query of Payments.RetrieveCashShift. A
// nil field is left out.
type PaymentsRetrieveCashShiftParams struct {
	LocationID *string
}

func (p *PaymentsRetrieveCashShiftParams) query() url.Values {
	query := url.Values{}
	if p == nil {
		return query
	}
	setQuery(query, "location_id", p.LocationID)
	return query
}

// RetrieveCashShift calls GET /cash-shifts/{id}: retrieve a till shift.
func (r *PaymentsResource) RetrieveCashShift(ctx context.Context, id string, params *PaymentsRetrieveCashShiftParams) (*CashShiftDetail, error) {
	segment, err := pathID(id)
	if err != nil {
		return nil, err
	}
	var out CashShiftDetail
	if err := r.client.do(ctx, "GET", "/cash-shifts/"+segment, params.query(), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// PaymentsListRefundsParams is the query of Payments.ListRefunds. A nil field
// is left out.
type PaymentsListRefundsParams struct {
	Limit      *int64
	Cursor     *string
	LocationID *string
	PaymentID  *string
	// One of: pending, completed, failed, in_review.
	Status *string
}

func (p *PaymentsListRefundsParams) query() url.Values {
	query := url.Values{}
	if p == nil {
		return query
	}
	setQuery(query, "limit", p.Limit)
	setQuery(query, "cursor", p.Cursor)
	setQuery(query, "location_id", p.LocationID)
	setQuery(query, "payment_id", p.PaymentID)
	setQuery(query, "status", p.Status)
	return query
}

func (p *PaymentsListRefundsParams) setCursor(cursor *string) { p.Cursor = cursor }

// ListRefunds calls GET /refunds: list refunds.
func (r *PaymentsResource) ListRefunds(ctx context.Context, params *PaymentsListRefundsParams) (*RefundList, error) {
	var out RefundList
	if err := r.client.do(ctx, "GET", "/refunds", params.query(), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// RetrieveRefund calls GET /refunds/{id}: retrieve a refund.
func (r *PaymentsResource) RetrieveRefund(ctx context.Context, id string) (*Refund, error) {
	segment, err := pathID(id)
	if err != nil {
		return nil, err
	}
	var out Refund
	if err := r.client.do(ctx, "GET", "/refunds/"+segment, nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// PaymentsListDisputesParams is the query of Payments.ListDisputes. A nil field
// is left out.
type PaymentsListDisputesParams struct {
	Limit      *int64
	Cursor     *string
	LocationID *string
	PaymentID  *string
	// One of: open, won, lost.
	Status *string
}

func (p *PaymentsListDisputesParams) query() url.Values {
	query := url.Values{}
	if p == nil {
		return query
	}
	setQuery(query, "limit", p.Limit)
	setQuery(query, "cursor", p.Cursor)
	setQuery(query, "location_id", p.LocationID)
	setQuery(query, "payment_id", p.PaymentID)
	setQuery(query, "status", p.Status)
	return query
}

func (p *PaymentsListDisputesParams) setCursor(cursor *string) { p.Cursor = cursor }

// ListDisputes calls GET /disputes: list disputes.
func (r *PaymentsResource) ListDisputes(ctx context.Context, params *PaymentsListDisputesParams) (*DisputeList, error) {
	var out DisputeList
	if err := r.client.do(ctx, "GET", "/disputes", params.query(), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// RetrieveDispute calls GET /disputes/{id}: retrieve a dispute.
func (r *PaymentsResource) RetrieveDispute(ctx context.Context, id string) (*Dispute, error) {
	segment, err := pathID(id)
	if err != nil {
		return nil, err
	}
	var out Dispute
	if err := r.client.do(ctx, "GET", "/disputes/"+segment, nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// WorkOrdersResource is the workOrders of the API: client.WorkOrders.
type WorkOrdersResource struct{ client *Client }

// WorkOrdersListStagesParams is the query of WorkOrders.ListStages. A nil field
// is left out.
type WorkOrdersListStagesParams struct {
	LocationID *string
}

func (p *WorkOrdersListStagesParams) query() url.Values {
	query := url.Values{}
	if p == nil {
		return query
	}
	setQuery(query, "location_id", p.LocationID)
	return query
}

// ListStages calls GET /work-order-stages: list work order stages.
func (r *WorkOrdersResource) ListStages(ctx context.Context, params *WorkOrdersListStagesParams) (*WorkOrderStageList, error) {
	var out WorkOrderStageList
	if err := r.client.do(ctx, "GET", "/work-order-stages", params.query(), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// WorkOrdersListAssetKindsParams is the query of WorkOrders.ListAssetKinds. A
// nil field is left out.
type WorkOrdersListAssetKindsParams struct {
	LocationID *string
}

func (p *WorkOrdersListAssetKindsParams) query() url.Values {
	query := url.Values{}
	if p == nil {
		return query
	}
	setQuery(query, "location_id", p.LocationID)
	return query
}

// ListAssetKinds calls GET /asset-kinds: list asset kinds.
func (r *WorkOrdersResource) ListAssetKinds(ctx context.Context, params *WorkOrdersListAssetKindsParams) (*AssetKindList, error) {
	var out AssetKindList
	if err := r.client.do(ctx, "GET", "/asset-kinds", params.query(), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// WorkOrdersListAssetsParams is the query of WorkOrders.ListAssets. A nil field
// is left out.
type WorkOrdersListAssetsParams struct {
	Limit        *int64
	Cursor       *string
	LocationID   *string
	CustomerID   *string
	KindID       *string
	UpdatedAfter *string
}

func (p *WorkOrdersListAssetsParams) query() url.Values {
	query := url.Values{}
	if p == nil {
		return query
	}
	setQuery(query, "limit", p.Limit)
	setQuery(query, "cursor", p.Cursor)
	setQuery(query, "location_id", p.LocationID)
	setQuery(query, "customer_id", p.CustomerID)
	setQuery(query, "kind_id", p.KindID)
	setQuery(query, "updated_after", p.UpdatedAfter)
	return query
}

func (p *WorkOrdersListAssetsParams) setCursor(cursor *string) { p.Cursor = cursor }

// ListAssets calls GET /assets: list assets.
func (r *WorkOrdersResource) ListAssets(ctx context.Context, params *WorkOrdersListAssetsParams) (*AssetList, error) {
	var out AssetList
	if err := r.client.do(ctx, "GET", "/assets", params.query(), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// RetrieveAsset calls GET /assets/{id}: retrieve an asset.
func (r *WorkOrdersResource) RetrieveAsset(ctx context.Context, id string) (*Asset, error) {
	segment, err := pathID(id)
	if err != nil {
		return nil, err
	}
	var out Asset
	if err := r.client.do(ctx, "GET", "/assets/"+segment, nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// CreateAsset calls POST /assets: create an asset.
func (r *WorkOrdersResource) CreateAsset(ctx context.Context, body *AssetCreate) (*Asset, error) {
	var out Asset
	if err := r.client.do(ctx, "POST", "/assets", nil, body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// UpdateAsset calls PUT /assets/{id}: update an asset.
func (r *WorkOrdersResource) UpdateAsset(ctx context.Context, id string, body *AssetUpdate) (*Asset, error) {
	segment, err := pathID(id)
	if err != nil {
		return nil, err
	}
	var out Asset
	if err := r.client.do(ctx, "PUT", "/assets/"+segment, nil, body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// WorkOrdersListParams is the query of WorkOrders.List. A nil field is left
// out.
type WorkOrdersListParams struct {
	Limit      *int64
	Cursor     *string
	LocationID *string
	CustomerID *string
	AssetID    *string
	StageID    *string
	// One of: open, delivered, canceled.
	Status       *string
	UpdatedAfter *string
}

func (p *WorkOrdersListParams) query() url.Values {
	query := url.Values{}
	if p == nil {
		return query
	}
	setQuery(query, "limit", p.Limit)
	setQuery(query, "cursor", p.Cursor)
	setQuery(query, "location_id", p.LocationID)
	setQuery(query, "customer_id", p.CustomerID)
	setQuery(query, "asset_id", p.AssetID)
	setQuery(query, "stage_id", p.StageID)
	setQuery(query, "status", p.Status)
	setQuery(query, "updated_after", p.UpdatedAfter)
	return query
}

func (p *WorkOrdersListParams) setCursor(cursor *string) { p.Cursor = cursor }

// List calls GET /work-orders: list work orders.
func (r *WorkOrdersResource) List(ctx context.Context, params *WorkOrdersListParams) (*WorkOrderList, error) {
	var out WorkOrderList
	if err := r.client.do(ctx, "GET", "/work-orders", params.query(), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Retrieve calls GET /work-orders/{id}: retrieve a work order.
func (r *WorkOrdersResource) Retrieve(ctx context.Context, id string) (*WorkOrder, error) {
	segment, err := pathID(id)
	if err != nil {
		return nil, err
	}
	var out WorkOrder
	if err := r.client.do(ctx, "GET", "/work-orders/"+segment, nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Create calls POST /work-orders: create a work order.
func (r *WorkOrdersResource) Create(ctx context.Context, body *WorkOrderCreate) (*WorkOrder, error) {
	var out WorkOrder
	if err := r.client.do(ctx, "POST", "/work-orders", nil, body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Update calls PUT /work-orders/{id}: update a work order.
func (r *WorkOrdersResource) Update(ctx context.Context, id string, body *WorkOrderUpdate) (*WorkOrder, error) {
	segment, err := pathID(id)
	if err != nil {
		return nil, err
	}
	var out WorkOrder
	if err := r.client.do(ctx, "PUT", "/work-orders/"+segment, nil, body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// AddItem calls POST /work-orders/{id}/items: add an item to a work order.
func (r *WorkOrdersResource) AddItem(ctx context.Context, id string, body *WorkOrderItemCreate) (*WorkOrder, error) {
	segment, err := pathID(id)
	if err != nil {
		return nil, err
	}
	var out WorkOrder
	if err := r.client.do(ctx, "POST", "/work-orders/"+segment+"/items", nil, body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// UpdateItem calls POST /work-orders/{id}/items/update: update a work order
// item.
func (r *WorkOrdersResource) UpdateItem(ctx context.Context, id string, body *WorkOrderItemUpdate) (*WorkOrder, error) {
	segment, err := pathID(id)
	if err != nil {
		return nil, err
	}
	var out WorkOrder
	if err := r.client.do(ctx, "POST", "/work-orders/"+segment+"/items/update", nil, body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// DeleteItem calls POST /work-orders/{id}/items/delete: delete a work order
// item.
func (r *WorkOrdersResource) DeleteItem(ctx context.Context, id string, body *WorkOrderItemDelete) (*WorkOrder, error) {
	segment, err := pathID(id)
	if err != nil {
		return nil, err
	}
	var out WorkOrder
	if err := r.client.do(ctx, "POST", "/work-orders/"+segment+"/items/delete", nil, body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// SendQuote calls POST /work-orders/{id}/quote: send a work order's quote.
func (r *WorkOrdersResource) SendQuote(ctx context.Context, id string, body *SendWorkOrderQuoteBody) (*WorkOrder, error) {
	segment, err := pathID(id)
	if err != nil {
		return nil, err
	}
	var out WorkOrder
	if err := r.client.do(ctx, "POST", "/work-orders/"+segment+"/quote", nil, body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// DecideItems calls POST /work-orders/{id}/decisions: record answers to a work
// order's items.
func (r *WorkOrdersResource) DecideItems(ctx context.Context, id string, body *WorkOrderDecisions) (*WorkOrder, error) {
	segment, err := pathID(id)
	if err != nil {
		return nil, err
	}
	var out WorkOrder
	if err := r.client.do(ctx, "POST", "/work-orders/"+segment+"/decisions", nil, body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Move calls POST /work-orders/{id}/move: move a work order to another stage.
func (r *WorkOrdersResource) Move(ctx context.Context, id string, body *WorkOrderMove) (*WorkOrder, error) {
	segment, err := pathID(id)
	if err != nil {
		return nil, err
	}
	var out WorkOrder
	if err := r.client.do(ctx, "POST", "/work-orders/"+segment+"/move", nil, body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// RecordPayment calls POST /work-orders/{id}/payments: record a work order's
// payment collected elsewhere.
func (r *WorkOrdersResource) RecordPayment(ctx context.Context, id string, body *WorkOrderPayment) (*WorkOrder, error) {
	segment, err := pathID(id)
	if err != nil {
		return nil, err
	}
	var out WorkOrder
	if err := r.client.do(ctx, "POST", "/work-orders/"+segment+"/payments", nil, body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// DiningRoomResource is the diningRoom of the API: client.DiningRoom.
type DiningRoomResource struct{ client *Client }

// DiningRoomListTablesParams is the query of DiningRoom.ListTables. A nil field
// is left out.
type DiningRoomListTablesParams struct {
	LocationID *string
}

func (p *DiningRoomListTablesParams) query() url.Values {
	query := url.Values{}
	if p == nil {
		return query
	}
	setQuery(query, "location_id", p.LocationID)
	return query
}

// ListTables calls GET /tables: list tables.
func (r *DiningRoomResource) ListTables(ctx context.Context, params *DiningRoomListTablesParams) (*DiningTableList, error) {
	var out DiningTableList
	if err := r.client.do(ctx, "GET", "/tables", params.query(), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// DiningRoomRetrieveDiningSettingsParams is the query of
// DiningRoom.RetrieveDiningSettings. A nil field is left out.
type DiningRoomRetrieveDiningSettingsParams struct {
	LocationID *string
}

func (p *DiningRoomRetrieveDiningSettingsParams) query() url.Values {
	query := url.Values{}
	if p == nil {
		return query
	}
	setQuery(query, "location_id", p.LocationID)
	return query
}

// RetrieveDiningSettings calls GET /dining-settings: retrieve the dining room's
// settings.
func (r *DiningRoomResource) RetrieveDiningSettings(ctx context.Context, params *DiningRoomRetrieveDiningSettingsParams) (*DiningSettings, error) {
	var out DiningSettings
	if err := r.client.do(ctx, "GET", "/dining-settings", params.query(), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// DiningRoomListTableBillsParams is the query of DiningRoom.ListTableBills. A
// nil field is left out.
type DiningRoomListTableBillsParams struct {
	Limit      *int64
	Cursor     *string
	LocationID *string
	// One of: open, closed.
	Status      *string
	TableID     *string
	OpenedAfter *string
}

func (p *DiningRoomListTableBillsParams) query() url.Values {
	query := url.Values{}
	if p == nil {
		return query
	}
	setQuery(query, "limit", p.Limit)
	setQuery(query, "cursor", p.Cursor)
	setQuery(query, "location_id", p.LocationID)
	setQuery(query, "status", p.Status)
	setQuery(query, "table_id", p.TableID)
	setQuery(query, "opened_after", p.OpenedAfter)
	return query
}

func (p *DiningRoomListTableBillsParams) setCursor(cursor *string) { p.Cursor = cursor }

// ListTableBills calls GET /table-bills: list table bills.
func (r *DiningRoomResource) ListTableBills(ctx context.Context, params *DiningRoomListTableBillsParams) (*TableBillList, error) {
	var out TableBillList
	if err := r.client.do(ctx, "GET", "/table-bills", params.query(), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// RetrieveTableBill calls GET /table-bills/{id}: retrieve a table bill.
func (r *DiningRoomResource) RetrieveTableBill(ctx context.Context, id string) (*TableBill, error) {
	segment, err := pathID(id)
	if err != nil {
		return nil, err
	}
	var out TableBill
	if err := r.client.do(ctx, "GET", "/table-bills/"+segment, nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// DiningRoomOpenTableBillParams is the query of DiningRoom.OpenTableBill. A nil
// field is left out.
type DiningRoomOpenTableBillParams struct {
	LocationID *string
}

func (p *DiningRoomOpenTableBillParams) query() url.Values {
	query := url.Values{}
	if p == nil {
		return query
	}
	setQuery(query, "location_id", p.LocationID)
	return query
}

// OpenTableBill calls POST /table-bills: open a table's bill.
func (r *DiningRoomResource) OpenTableBill(ctx context.Context, body *TableBillCreate, params *DiningRoomOpenTableBillParams) (*TableBill, error) {
	var out TableBill
	if err := r.client.do(ctx, "POST", "/table-bills", params.query(), body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// UpdateTableBill calls POST /table-bills/{id}: update a table bill.
func (r *DiningRoomResource) UpdateTableBill(ctx context.Context, id string, body *TableBillUpdate) (*TableBill, error) {
	segment, err := pathID(id)
	if err != nil {
		return nil, err
	}
	var out TableBill
	if err := r.client.do(ctx, "POST", "/table-bills/"+segment, nil, body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// CreateTableBillOrder calls POST /table-bills/{id}/orders: order for a table.
func (r *DiningRoomResource) CreateTableBillOrder(ctx context.Context, id string, body *TableBillOrder) (*Order, error) {
	segment, err := pathID(id)
	if err != nil {
		return nil, err
	}
	var out Order
	if err := r.client.do(ctx, "POST", "/table-bills/"+segment+"/orders", nil, body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// MoveTableBill calls POST /table-bills/{id}/move: move a bill to another
// table.
func (r *DiningRoomResource) MoveTableBill(ctx context.Context, id string, body *TableBillMove) (*TableBill, error) {
	segment, err := pathID(id)
	if err != nil {
		return nil, err
	}
	var out TableBill
	if err := r.client.do(ctx, "POST", "/table-bills/"+segment+"/move", nil, body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// RecordTableBillPayment calls POST /table-bills/{id}/payments: record a
// table's payment.
func (r *DiningRoomResource) RecordTableBillPayment(ctx context.Context, id string, body *TableBillPayment) (*TableBill, error) {
	segment, err := pathID(id)
	if err != nil {
		return nil, err
	}
	var out TableBill
	if err := r.client.do(ctx, "POST", "/table-bills/"+segment+"/payments", nil, body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// CloseTableBill calls POST /table-bills/{id}/close: close a table's bill.
func (r *DiningRoomResource) CloseTableBill(ctx context.Context, id string, body *CloseTableBillBody) (*TableBill, error) {
	segment, err := pathID(id)
	if err != nil {
		return nil, err
	}
	var out TableBill
	if err := r.client.do(ctx, "POST", "/table-bills/"+segment+"/close", nil, body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// DiningRoomRetrieveTableAvailabilityParams is the query of
// DiningRoom.RetrieveTableAvailability. A nil field is left out.
type DiningRoomRetrieveTableAvailabilityParams struct {
	LocationID *string
	Date       string
	Guests     int64
	AreaID     *string
}

func (p *DiningRoomRetrieveTableAvailabilityParams) query() url.Values {
	query := url.Values{}
	if p == nil {
		return query
	}
	setQuery(query, "location_id", p.LocationID)
	setQuery(query, "date", p.Date)
	setQuery(query, "guests", p.Guests)
	setQuery(query, "area_id", p.AreaID)
	return query
}

// RetrieveTableAvailability calls GET /table-availability: retrieve the free
// times for a table.
func (r *DiningRoomResource) RetrieveTableAvailability(ctx context.Context, params *DiningRoomRetrieveTableAvailabilityParams) (*TableAvailability, error) {
	var out TableAvailability
	if err := r.client.do(ctx, "GET", "/table-availability", params.query(), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// DiningRoomListTableReservationsParams is the query of
// DiningRoom.ListTableReservations. A nil field is left out.
type DiningRoomListTableReservationsParams struct {
	Limit      *int64
	Cursor     *string
	LocationID *string
	// One of: awaiting_deposit, confirmed, seated, no_show, canceled.
	Status       *string
	StartsAfter  *string
	StartsBefore *string
	CustomerID   *string
}

func (p *DiningRoomListTableReservationsParams) query() url.Values {
	query := url.Values{}
	if p == nil {
		return query
	}
	setQuery(query, "limit", p.Limit)
	setQuery(query, "cursor", p.Cursor)
	setQuery(query, "location_id", p.LocationID)
	setQuery(query, "status", p.Status)
	setQuery(query, "starts_after", p.StartsAfter)
	setQuery(query, "starts_before", p.StartsBefore)
	setQuery(query, "customer_id", p.CustomerID)
	return query
}

func (p *DiningRoomListTableReservationsParams) setCursor(cursor *string) { p.Cursor = cursor }

// ListTableReservations calls GET /table-reservations: list table reservations.
func (r *DiningRoomResource) ListTableReservations(ctx context.Context, params *DiningRoomListTableReservationsParams) (*TableReservationList, error) {
	var out TableReservationList
	if err := r.client.do(ctx, "GET", "/table-reservations", params.query(), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// RetrieveTableReservation calls GET /table-reservations/{id}: retrieve a table
// reservation.
func (r *DiningRoomResource) RetrieveTableReservation(ctx context.Context, id string) (*TableReservation, error) {
	segment, err := pathID(id)
	if err != nil {
		return nil, err
	}
	var out TableReservation
	if err := r.client.do(ctx, "GET", "/table-reservations/"+segment, nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// DiningRoomCreateTableReservationParams is the query of
// DiningRoom.CreateTableReservation. A nil field is left out.
type DiningRoomCreateTableReservationParams struct {
	LocationID *string
}

func (p *DiningRoomCreateTableReservationParams) query() url.Values {
	query := url.Values{}
	if p == nil {
		return query
	}
	setQuery(query, "location_id", p.LocationID)
	return query
}

// CreateTableReservation calls POST /table-reservations: reserve a table.
func (r *DiningRoomResource) CreateTableReservation(ctx context.Context, body *TableReservationCreate, params *DiningRoomCreateTableReservationParams) (*TableReservation, error) {
	var out TableReservation
	if err := r.client.do(ctx, "POST", "/table-reservations", params.query(), body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// UpdateTableReservation calls POST /table-reservations/{id}: update a table
// reservation.
func (r *DiningRoomResource) UpdateTableReservation(ctx context.Context, id string, body *TableReservationUpdate) (*TableReservation, error) {
	segment, err := pathID(id)
	if err != nil {
		return nil, err
	}
	var out TableReservation
	if err := r.client.do(ctx, "POST", "/table-reservations/"+segment, nil, body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// CancelTableReservation calls POST /table-reservations/{id}/cancel: cancel a
// table reservation.
func (r *DiningRoomResource) CancelTableReservation(ctx context.Context, id string, body *TableReservationCancel) (*TableReservation, error) {
	segment, err := pathID(id)
	if err != nil {
		return nil, err
	}
	var out TableReservation
	if err := r.client.do(ctx, "POST", "/table-reservations/"+segment+"/cancel", nil, body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// SeatTableReservation calls POST /table-reservations/{id}/seat: seat a table
// reservation.
func (r *DiningRoomResource) SeatTableReservation(ctx context.Context, id string, body *TableReservationSeat) (*TableReservation, error) {
	segment, err := pathID(id)
	if err != nil {
		return nil, err
	}
	var out TableReservation
	if err := r.client.do(ctx, "POST", "/table-reservations/"+segment+"/seat", nil, body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// MarkTableReservationNoShow calls POST /table-reservations/{id}/no-show: mark
// a table reservation as a no-show.
func (r *DiningRoomResource) MarkTableReservationNoShow(ctx context.Context, id string, body *MarkTableReservationNoShowBody) (*TableReservation, error) {
	segment, err := pathID(id)
	if err != nil {
		return nil, err
	}
	var out TableReservation
	if err := r.client.do(ctx, "POST", "/table-reservations/"+segment+"/no-show", nil, body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// InvoicesResource is the invoices of the API: client.Invoices.
type InvoicesResource struct{ client *Client }

// InvoicesListParams is the query of Invoices.List. A nil field is left out.
type InvoicesListParams struct {
	Limit      *int64
	Cursor     *string
	LocationID *string
	// One of: invoice, credit_note.
	Kind       *string
	PaymentID  *string
	CustomerID *string
}

func (p *InvoicesListParams) query() url.Values {
	query := url.Values{}
	if p == nil {
		return query
	}
	setQuery(query, "limit", p.Limit)
	setQuery(query, "cursor", p.Cursor)
	setQuery(query, "location_id", p.LocationID)
	setQuery(query, "kind", p.Kind)
	setQuery(query, "payment_id", p.PaymentID)
	setQuery(query, "customer_id", p.CustomerID)
	return query
}

func (p *InvoicesListParams) setCursor(cursor *string) { p.Cursor = cursor }

// List calls GET /invoices: list invoices.
func (r *InvoicesResource) List(ctx context.Context, params *InvoicesListParams) (*InvoiceList, error) {
	var out InvoiceList
	if err := r.client.do(ctx, "GET", "/invoices", params.query(), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Retrieve calls GET /invoices/{id}: retrieve an invoice.
func (r *InvoicesResource) Retrieve(ctx context.Context, id string) (*Invoice, error) {
	segment, err := pathID(id)
	if err != nil {
		return nil, err
	}
	var out Invoice
	if err := r.client.do(ctx, "GET", "/invoices/"+segment, nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// WebhooksResource is the webhooks of the API: client.Webhooks.
type WebhooksResource struct{ client *Client }

// WebhooksListEndpointsParams is the query of Webhooks.ListEndpoints. A nil
// field is left out.
type WebhooksListEndpointsParams struct {
	Limit  *int64
	Cursor *string
}

func (p *WebhooksListEndpointsParams) query() url.Values {
	query := url.Values{}
	if p == nil {
		return query
	}
	setQuery(query, "limit", p.Limit)
	setQuery(query, "cursor", p.Cursor)
	return query
}

func (p *WebhooksListEndpointsParams) setCursor(cursor *string) { p.Cursor = cursor }

// ListEndpoints calls GET /webhook-endpoints: list webhook endpoints.
func (r *WebhooksResource) ListEndpoints(ctx context.Context, params *WebhooksListEndpointsParams) (*WebhookEndpointList, error) {
	var out WebhookEndpointList
	if err := r.client.do(ctx, "GET", "/webhook-endpoints", params.query(), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// CreateEndpoint calls POST /webhook-endpoints: create a webhook endpoint.
func (r *WebhooksResource) CreateEndpoint(ctx context.Context, body *WebhookEndpointCreate) (*WebhookEndpointCreated, error) {
	var out WebhookEndpointCreated
	if err := r.client.do(ctx, "POST", "/webhook-endpoints", nil, body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// UpdateEndpoint calls PUT /webhook-endpoints/{id}: update a webhook endpoint.
func (r *WebhooksResource) UpdateEndpoint(ctx context.Context, id string, body *WebhookEndpointUpdate) (*WebhookEndpoint, error) {
	segment, err := pathID(id)
	if err != nil {
		return nil, err
	}
	var out WebhookEndpoint
	if err := r.client.do(ctx, "PUT", "/webhook-endpoints/"+segment, nil, body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// DeleteEndpoint calls POST /webhook-endpoints/{id}/delete: delete a webhook
// endpoint.
func (r *WebhooksResource) DeleteEndpoint(ctx context.Context, id string, body *DeleteWebhookEndpointBody) (*WebhookEndpointDeleted, error) {
	segment, err := pathID(id)
	if err != nil {
		return nil, err
	}
	var out WebhookEndpointDeleted
	if err := r.client.do(ctx, "POST", "/webhook-endpoints/"+segment+"/delete", nil, body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// SendTest calls POST /webhook-endpoints/{id}/test: send a test event.
func (r *WebhooksResource) SendTest(ctx context.Context, id string, body *SendTestWebhookBody) (*WebhookTest, error) {
	segment, err := pathID(id)
	if err != nil {
		return nil, err
	}
	var out WebhookTest
	if err := r.client.do(ctx, "POST", "/webhook-endpoints/"+segment+"/test", nil, body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// WebhooksListDeliveriesParams is the query of Webhooks.ListDeliveries. A nil
// field is left out.
type WebhooksListDeliveriesParams struct {
	Limit  *int64
	Cursor *string
	// One of: pending, delivered, failed.
	Status *string
}

func (p *WebhooksListDeliveriesParams) query() url.Values {
	query := url.Values{}
	if p == nil {
		return query
	}
	setQuery(query, "limit", p.Limit)
	setQuery(query, "cursor", p.Cursor)
	setQuery(query, "status", p.Status)
	return query
}

func (p *WebhooksListDeliveriesParams) setCursor(cursor *string) { p.Cursor = cursor }

// ListDeliveries calls GET /webhook-endpoints/{id}/deliveries: list an
// endpoint's deliveries.
func (r *WebhooksResource) ListDeliveries(ctx context.Context, id string, params *WebhooksListDeliveriesParams) (*WebhookDeliveryList, error) {
	segment, err := pathID(id)
	if err != nil {
		return nil, err
	}
	var out WebhookDeliveryList
	if err := r.client.do(ctx, "GET", "/webhook-endpoints/"+segment+"/deliveries", params.query(), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// RetryDelivery calls POST /webhook-deliveries/{id}/retry: send a delivery
// again.
func (r *WebhooksResource) RetryDelivery(ctx context.Context, id string, body *RetryWebhookDeliveryBody) (*WebhookDelivery, error) {
	segment, err := pathID(id)
	if err != nil {
		return nil, err
	}
	var out WebhookDelivery
	if err := r.client.do(ctx, "POST", "/webhook-deliveries/"+segment+"/retry", nil, body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// EventsResource is the events of the API: client.Events.
type EventsResource struct{ client *Client }

// EventsListParams is the query of Events.List. A nil field is left out.
type EventsListParams struct {
	Limit  *int64
	Cursor *string
	// One of: order.created, order.updated, order.overdue,
	// order_intake.updated, product.created, product.updated, product.deleted,
	// product.stock_changed, table_bill.opened, table_bill.updated,
	// table_bill.closed, table_reservation.created, table_reservation.updated,
	// booking.created, booking.updated, class_session.created,
	// class_session.updated, enrollment.created, enrollment.updated,
	// enrollment.waitlist_offered, membership.created, membership.updated,
	// membership.payment_due, membership.payment_paid, membership.expired,
	// membership.plan_change_requested, membership.renewal_requested,
	// check_in.created, work_order.created, work_order.updated, asset.created,
	// asset.updated, service.created, service.updated, professional.created,
	// professional.updated, block.created, block.deleted, customer.created,
	// customer.updated, record.completed, conversation.handoff_requested,
	// conversation.resolved, message.received, survey.responded,
	// payment.created, payment.paid, payment.failed, payment.expired,
	// payment.canceled, payment.refunded, payment.review_required,
	// payment.disputed, invoice.issued, credit_note.issued.
	Type *string
}

func (p *EventsListParams) query() url.Values {
	query := url.Values{}
	if p == nil {
		return query
	}
	setQuery(query, "limit", p.Limit)
	setQuery(query, "cursor", p.Cursor)
	setQuery(query, "type", p.Type)
	return query
}

func (p *EventsListParams) setCursor(cursor *string) { p.Cursor = cursor }

// List calls GET /events: list events.
func (r *EventsResource) List(ctx context.Context, params *EventsListParams) (*EventList, error) {
	var out EventList
	if err := r.client.do(ctx, "GET", "/events", params.query(), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

type AccessCheckCustomer struct {
	ID         string  `json:"id"`
	ExternalID *string `json:"external_id"`
	Name       *string `json:"name"`
	Phone      *string `json:"phone"`
}

// AccessCheck is the door's answer for one person, at one moment.
type AccessCheck struct {
	// Send it as `access_check_id` to register the check-in.
	ID         string `json:"id"`
	Object     string `json:"object"`
	LocationID string `json:"location_id"`
	// Whether the door opens for them now.
	Allowed bool `json:"allowed"`
	// Why. `membership_current` lets them in. `no_subscription`: not a member.
	// `access_not_included`: their plan does not cover visits.
	// `membership_not_started`: it starts later. `expired_membership`: the paid
	// period ended, even while the plan's days to pay still run.
	// `benefit_exhausted`: no visits left. `record_required`: the business asks
	// for a record (a medical clearance, for example) they have not given or
	// that expired. `inactive_subscription`: `past_due`, paused, cancelled, or
	// held by a payment dispute. `customer_not_found`: nobody with that
	// document or code. `ambiguous_document`: several customers share the
	// document, so nobody is named. One of: membership_current,
	// no_subscription, access_not_included, membership_not_started,
	// expired_membership, benefit_exhausted, record_required,
	// inactive_subscription, customer_not_found, ambiguous_document.
	ReasonCode string `json:"reason_code"`
	// Who it is. Null when nobody was found.
	Customer *AccessCheckCustomer `json:"customer"`
	// The membership that decided it. Null when the customer has none.
	Membership *Membership `json:"membership"`
	// A moment in UTC, in ISO 8601.
	CheckedAt string `json:"checked_at"`
}

type AccessCheckCreate struct {
	// The document number the person shows.
	Document *string `json:"document,omitempty"`
	// The member's access code, as Wonkka gave it to them.
	AccessCode *string `json:"access_code,omitempty"`
	// The customer's `id`, or `ext:` followed by your `external_id`, when your
	// system already knows who it is.
	CustomerID *string `json:"customer_id,omitempty"`
}

type AccountWorkspace struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	// ISO 3166-1 alpha-2 country the business sells in.
	Country string `json:"country"`
	// ISO 4217 currency of every price in the workspace.
	Currency string `json:"currency"`
	Timezone string `json:"timezone"`
	// The business's logo. Null when it has none.
	LogoURL *string `json:"logo_url"`
	// The business's public site, where its customers see what it sells: on its
	// own domain when it has one, else on Wonkka's. Null until the business
	// publishes it.
	SiteURL *string `json:"site_url"`
}

type AccountApiKey struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	// One of: locations:read, products:read, products:write, customers:read,
	// customers:write, customers.notes:read, customers.notes:write,
	// records:read, records:write, conversations:read, conversations:write,
	// messages:read, surveys:read, assistant.knowledge:read,
	// assistant.knowledge:write, orders:read, orders:write, bookings:read,
	// bookings:write, services:write, classes:read, classes:write,
	// memberships:read, memberships:write, work_orders:read, work_orders:write,
	// dining:read, dining:write, access:read, access:write, payments:read,
	// payments:write, refunds:write, invoices:read, events:read, webhooks:read,
	// webhooks:write.
	Scopes []string `json:"scopes"`
	// The only location the key reaches, or null when it reaches all.
	LocationID *string `json:"location_id"`
}

// Account is the workspace and the API key behind a request.
type Account struct {
	Object string `json:"object"`
	// `test` for a `wk_test_` key: the sandbox, where no money moves and no
	// real customer is written to. `live` for a `wk_live_` key. One of: live,
	// test.
	Environment string           `json:"environment"`
	Workspace   AccountWorkspace `json:"workspace"`
	// What the workspace has switched on in the locations the key reaches. An
	// endpoint of a module that is off answers with its `*.not_enabled` error.
	// One of: reservations, rentals, classes, memberships, access, commerce,
	// counter, dining, work_orders, records, payments, staff, resources,
	// analytics, advanced_catalog, satisfaction_surveys, automatic_printing,
	// electronic_invoicing.
	Modules []string      `json:"modules"`
	APIKey  AccountApiKey `json:"api_key"`
}

type AssetCustomer struct {
	ID         string  `json:"id"`
	ExternalID *string `json:"external_id"`
	Name       *string `json:"name"`
	Phone      *string `json:"phone"`
}

type AssetKind struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type AssetMaintenance struct {
	EveryMonths *int64 `json:"every_months,omitempty"`
	// Needs `every_months` too.
	EveryReading *int64 `json:"every_reading,omitempty"`
}

// Asset is something a customer brings to the business, with its history of
// work orders.
type Asset struct {
	ID         string        `json:"id"`
	Object     string        `json:"object"`
	LocationID string        `json:"location_id"`
	Customer   AssetCustomer `json:"customer"`
	Kind       AssetKind     `json:"kind"`
	// How it reads, built from its kind's title fields.
	Title string `json:"title"`
	// Its values, by the `id` of each field of its kind.
	Values      any             `json:"values"`
	Notes       *string         `json:"notes"`
	Maintenance json.RawMessage `json:"maintenance"`
	// The reading at its last visit.
	LastReading *int64 `json:"last_reading"`
	// When its last work order was delivered.
	LastServiceAt *string `json:"last_service_at"`
	// When its next maintenance is due. Null when no rule applies.
	NextMaintenanceAt *string `json:"next_maintenance_at"`
	// A moment in UTC, in ISO 8601.
	CreatedAt string `json:"created_at"`
	// A moment in UTC, in ISO 8601.
	UpdatedAt string `json:"updated_at"`
}

type AssetCreateMaintenance struct {
	EveryMonths *int64 `json:"every_months,omitempty"`
	// Needs `every_months` too.
	EveryReading *int64 `json:"every_reading,omitempty"`
}

type AssetCreate struct {
	// The location it is for. Required only when the workspace has several
	// locations and the API key is not limited to one.
	LocationID *string `json:"location_id,omitempty"`
	// Whose it is: the customer's `id`, or `ext:` followed by your
	// `external_id`.
	CustomerID string `json:"customer_id"`
	KindID     string `json:"kind_id"`
	// Its values, by the `id` of each field of its kind. Fields the kind does
	// not have are left out.
	Values      any                       `json:"values"`
	Notes       Nullable[string]          `json:"notes,omitempty"`
	Maintenance Nullable[json.RawMessage] `json:"maintenance,omitempty"`
}

type AssetKindList struct {
	Object string      `json:"object"`
	Data   []AssetKind `json:"data"`
	// Send it as `cursor` to read the next page. Null on the last page.
	NextCursor *string `json:"next_cursor"`
}

// PageData returns the items of the page.
func (p *AssetKindList) PageData() []AssetKind { return p.Data }

// PageNextCursor returns the cursor of the next page; nil on the last.
func (p *AssetKindList) PageNextCursor() *string { return p.NextCursor }

type AssetList struct {
	Object string  `json:"object"`
	Data   []Asset `json:"data"`
	// Send it as `cursor` to read the next page. Null on the last page.
	NextCursor *string `json:"next_cursor"`
}

// PageData returns the items of the page.
func (p *AssetList) PageData() []Asset { return p.Data }

// PageNextCursor returns the cursor of the next page; nil on the last.
func (p *AssetList) PageNextCursor() *string { return p.NextCursor }

type AssetUpdateMaintenance struct {
	EveryMonths *int64 `json:"every_months,omitempty"`
	// Needs `every_months` too.
	EveryReading *int64 `json:"every_reading,omitempty"`
}

type AssetUpdate struct {
	// Another kind for it. Left out: the one it has.
	KindID *string `json:"kind_id,omitempty"`
	// Its values, by the `id` of each field of its kind. Fields the kind does
	// not have are left out.
	Values any `json:"values"`
	// Left out: as it is. Null clears it.
	Notes       Nullable[string]          `json:"notes,omitempty"`
	Maintenance Nullable[json.RawMessage] `json:"maintenance,omitempty"`
}

type AssistantKnowledgeFaqsItem struct {
	ID       string `json:"id"`
	Question string `json:"question"`
	Answer   string `json:"answer"`
}

// AssistantKnowledge is what a location's assistant knows about the business
// beyond its catalog and agenda: its policies and frequent questions. An answer
// left empty is one the business did not write.
type AssistantKnowledge struct {
	Object     string `json:"object"`
	LocationID string `json:"location_id"`
	// What the business is and does, in its own words.
	BusinessDescription string `json:"business_description"`
	// What happens when a customer cancels or does not come.
	CancellationPolicy string `json:"cancellation_policy"`
	// How returns and exchanges of products work.
	ReturnsPolicy string `json:"returns_policy"`
	// How to get there and what to bring.
	ArrivalInstructions string `json:"arrival_instructions"`
	// Where else the business can be reached.
	AlternateContact string `json:"alternate_contact"`
	// The opening hours as the business tells them, beside the ones it set in
	// Wonkka.
	BusinessHours string `json:"business_hours"`
	// When the assistant should leave the conversation to a person.
	EscalationRules string `json:"escalation_rules"`
	// How the business picks a product the customer did not name exactly.
	ProductChoice string `json:"product_choice"`
	// The questions customers ask most, each answered.
	Faqs []AssistantKnowledgeFaqsItem `json:"faqs"`
	// Topics the assistant always passes to a person instead of answering, from
	// a closed list. `discount_request`: the customer asks for a discount or a
	// better price. `refund_or_return`: a refund, a return or an exchange.
	// `payment_problem`: a payment that failed, was charged twice or did not
	// arrive. `large_order`: buying wholesale or a large quantity.
	// `custom_quote`: a quote for an event, a group or something not in the
	// catalog. `health_question`: a health or medical question, or whether a
	// treatment suits them. `job_or_supplier`: working at the business, selling
	// to it or offering a partnership. One of: discount_request,
	// refund_or_return, payment_problem, large_order, custom_quote,
	// health_question, job_or_supplier.
	HandoffTopics []string `json:"handoff_topics"`
}

type AssistantKnowledgeWriteFaqsItem struct {
	Question string `json:"question"`
	Answer   string `json:"answer"`
}

type AssistantKnowledgeWrite struct {
	// What the business is and does, in its own words.
	BusinessDescription *string `json:"business_description,omitempty"`
	// What happens when a customer cancels or does not come.
	CancellationPolicy *string `json:"cancellation_policy,omitempty"`
	// How returns and exchanges of products work.
	ReturnsPolicy *string `json:"returns_policy,omitempty"`
	// How to get there and what to bring.
	ArrivalInstructions *string `json:"arrival_instructions,omitempty"`
	// Where else the business can be reached.
	AlternateContact *string `json:"alternate_contact,omitempty"`
	// The opening hours as the business tells them, beside the ones it set in
	// Wonkka.
	BusinessHours *string `json:"business_hours,omitempty"`
	// When the assistant should leave the conversation to a person.
	EscalationRules *string `json:"escalation_rules,omitempty"`
	// How the business picks a product the customer did not name exactly.
	ProductChoice *string `json:"product_choice,omitempty"`
	// The whole list of frequent questions: it replaces the one there was.
	Faqs *[]AssistantKnowledgeWriteFaqsItem `json:"faqs,omitempty"`
	// Topics the assistant always passes to a person instead of answering, from
	// a closed list. `discount_request`: the customer asks for a discount or a
	// better price. `refund_or_return`: a refund, a return or an exchange.
	// `payment_problem`: a payment that failed, was charged twice or did not
	// arrive. `large_order`: buying wholesale or a large quantity.
	// `custom_quote`: a quote for an event, a group or something not in the
	// catalog. `health_question`: a health or medical question, or whether a
	// treatment suits them. `job_or_supplier`: working at the business, selling
	// to it or offering a partnership. The list replaces the one there was;
	// send it empty to pass none. One of: discount_request, refund_or_return,
	// payment_problem, large_order, custom_quote, health_question,
	// job_or_supplier.
	HandoffTopics *[]string `json:"handoff_topics,omitempty"`
}

type AvailabilitySlotsItem struct {
	// A moment in UTC, in ISO 8601.
	StartsAt string `json:"starts_at"`
	// A moment in UTC, in ISO 8601.
	EndsAt string `json:"ends_at"`
	// Who is free at that time, for a service that needs a professional; empty
	// otherwise.
	ProfessionalIDs []string `json:"professional_ids"`
	// The units free at that time, for a service booked by unit; empty
	// otherwise.
	ResourceIDs []string `json:"resource_ids"`
}

type AvailabilityRentalStartsItemLengthsItem struct {
	// How many periods: what `POST /bookings` takes as `stay_units`.
	StayUnits int64 `json:"stay_units"`
	// A moment in UTC, in ISO 8601.
	EndsAt string `json:"ends_at"`
	Price  Money  `json:"price"`
}

type AvailabilityRentalStartsItem struct {
	// The date it can start on, in the location's time zone.
	Date string `json:"date"`
	// When it is handed over that day: what `POST /bookings` takes as
	// `starts_at`.
	StartsAt string `json:"starts_at"`
	// Each length it can be rented for from that date, with its list price for
	// all of it. It may skip one: one night can be taken or end on a closed day
	// while two are fine.
	Lengths []AvailabilityRentalStartsItemLengthsItem `json:"lengths"`
}

// Availability is the times a service can still be booked, on one day or over a
// few.
type Availability struct {
	Object    string `json:"object"`
	ServiceID string `json:"service_id"`
	// The day read, or the first one of a range.
	Date string `json:"date"`
	// The last day read: the same as `date` when one day was asked for.
	DateTo string `json:"date_to"`
	// The location's time zone, which `date` is read in.
	Timezone string                  `json:"timezone"`
	Slots    []AvailabilitySlotsItem `json:"slots"`
	// For a rental by dates, the period `rental_starts` counts and prices: the
	// one asked for, or the rental's own. What `POST /bookings` takes as
	// `stay_unit`. Null for a service booked by the hour. One of: day, night,
	// week, half_month, month.
	StayUnit *string `json:"stay_unit"`
	// For a rental by dates (the service's `rental_terms`), the dates it can
	// start on; its `slots` are empty. Lengths go up to 30 unless its minimum
	// or the `stay_units` asked for is longer. Null for a service booked by the
	// hour.
	RentalStarts []AvailabilityRentalStartsItem `json:"rental_starts"`
}

type BlockProfessional struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type BlockResource struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// Block is a stretch of time the agenda takes no bookings in: a closure of the
// location, or time off of a professional or a unit.
type Block struct {
	ID         string `json:"id"`
	Object     string `json:"object"`
	LocationID string `json:"location_id"`
	// What it closes: the whole location, one professional's agenda or one
	// unit. One of: location, professional, resource.
	Scope        string             `json:"scope"`
	Professional *BlockProfessional `json:"professional"`
	Resource     *BlockResource     `json:"resource"`
	// A moment in UTC, in ISO 8601.
	StartsAt string `json:"starts_at"`
	// A moment in UTC, in ISO 8601.
	EndsAt string `json:"ends_at"`
	// Why, as the customers who ask for that time are told.
	Reason *string `json:"reason"`
	// A moment in UTC, in ISO 8601.
	CreatedAt string `json:"created_at"`
	// A moment in UTC, in ISO 8601.
	UpdatedAt string `json:"updated_at"`
}

type BlockCreate struct {
	// When it starts, in ISO 8601.
	StartsAt string `json:"starts_at"`
	// When it ends, in ISO 8601: after `starts_at`, in the future and at most a
	// year later.
	EndsAt string `json:"ends_at"`
	// Only this professional's agenda. Left out with `resource_id`, the whole
	// location closes.
	ProfessionalID *string `json:"professional_id,omitempty"`
	// Only this unit. Not together with `professional_id`.
	ResourceID *string `json:"resource_id,omitempty"`
	// Why, as the customers who ask for that time are told.
	Reason *string `json:"reason,omitempty"`
	// Whether the classes it takes off the agenda are left for their members
	// with a fixed slot to make up another day. `false` for the business's own
	// holidays, when nobody gets a class back.
	Makeups *bool `json:"makeups,omitempty"`
}

type BlockDeleted struct {
	ID      string `json:"id"`
	Object  string `json:"object"`
	Deleted bool   `json:"deleted"`
}

type BlockList struct {
	Object string  `json:"object"`
	Data   []Block `json:"data"`
	// Send it as `cursor` to read the next page. Null on the last page.
	NextCursor *string `json:"next_cursor"`
}

// PageData returns the items of the page.
func (p *BlockList) PageData() []Block { return p.Data }

// PageNextCursor returns the cursor of the next page; nil on the last.
func (p *BlockList) PageNextCursor() *string { return p.NextCursor }

type BookingService struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type BookingProfessional struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type BookingResource struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type BookingCustomer struct {
	ID         string  `json:"id"`
	ExternalID *string `json:"external_id"`
	Name       *string `json:"name"`
	Phone      *string `json:"phone"`
}

type BookingVisit struct {
	Address string `json:"address"`
	// How to find or enter it: the floor, the doorbell.
	Details   *string  `json:"details"`
	Latitude  *float64 `json:"latitude"`
	Longitude *float64 `json:"longitude"`
}

// Booking is a time a customer reserved.
type Booking struct {
	ID     string `json:"id"`
	Object string `json:"object"`
	// The booking's number, as the business and the customer read it.
	Reference string `json:"reference"`
	// Your own id for it, when your system created it through the API.
	ExternalID *string `json:"external_id"`
	LocationID string  `json:"location_id"`
	// `pending_payment` holds the time while the customer pays; `confirmed` is
	// booked; `completed` already happened; `canceled` and `expired` freed the
	// time. One of: pending_payment, confirmed, completed, canceled, expired.
	Status string `json:"status"`
	// An appointment with the business, or something it rents out. One of:
	// appointment, rental.
	Kind    string         `json:"kind"`
	Service BookingService `json:"service"`
	// Who attends it, when the service has someone.
	Professional *BookingProfessional `json:"professional"`
	// The unit it takes (a court, a room), when the service is booked by unit.
	Resource *BookingResource `json:"resource"`
	// A moment in UTC, in ISO 8601.
	StartsAt string `json:"starts_at"`
	// A moment in UTC, in ISO 8601.
	EndsAt string `json:"ends_at"`
	// What a rental by dates was booked in; null for any other booking. One of:
	// day, night, week, half_month, month.
	StayUnit *string `json:"stay_unit"`
	// How many periods it was booked for; null for any other booking.
	StayUnits *int64           `json:"stay_units"`
	Customer  *BookingCustomer `json:"customer"`
	// Who comes, when it is not the customer who booked.
	AttendeeName *string `json:"attendee_name"`
	// Where the business goes, for a service it gives at the customer's
	// address. Null when the customer comes to the business.
	Visit *BookingVisit `json:"visit"`
	// Whether the customer came, as the team marked it once the time started.
	// Null while nobody said: it is not a no-show by default. One of: attended,
	// no_show.
	Attendance *string `json:"attendance"`
	// When the customer confirmed they are coming, from a reminder. Null until
	// they do, and again when the booking moves to another time.
	CustomerConfirmedAt *string `json:"customer_confirmed_at"`
	// What the business asks ahead to hold the time, when it asks for a
	// deposit; null when it asks for nothing or for the full price.
	Deposit *Money `json:"deposit"`
	// A public page of the booking, with the links that add it to the
	// customer's calendar.
	CalendarURL *string `json:"calendar_url"`
	Total       Money   `json:"total"`
	// What the business collected and still keeps, online or by hand:
	// everything collected less `refunded`.
	Paid Money `json:"paid"`
	// What was given back to the customer, of what they had paid.
	Refunded Money `json:"refunded"`
	// What is still owed: `total` less everything collected, which is `paid`
	// plus `refunded`, and never below 0. A refund does not reopen the debt:
	// paid in full and then refunded in full, it reads `paid` 0, `refunded` the
	// total and `balance` 0.
	Balance Money `json:"balance"`
	// One of: whatsapp, dashboard, import, api, system.
	Source string `json:"source"`
	// A moment in UTC, in ISO 8601.
	CreatedAt string `json:"created_at"`
	// A moment in UTC, in ISO 8601.
	UpdatedAt  string  `json:"updated_at"`
	CanceledAt *string `json:"canceled_at"`
}

type BookingAttendance struct {
	// `attended`: the customer came. `no_show`: they did not. `clear`: takes
	// the mark back, and the booking's `attendance` reads null again. One of:
	// attended, no_show, clear.
	Attendance string `json:"attendance"`
}

type BookingCancel struct {
	// Why it is cancelled. The customer reads it.
	Reason string `json:"reason"`
	// Whether the customer is told on WhatsApp. Left out, they are.
	NotifyCustomer *bool `json:"notify_customer,omitempty"`
}

// BookingCreateVisit is where the business goes. Required when the service's
// `place` is `customer`, and not read for any other. The zones the business
// serves bind only what customers book on their own, so check them before
// booking.
type BookingCreateVisit struct {
	Address string `json:"address"`
	// How to find or enter it: the floor, the doorbell.
	Details   *string  `json:"details,omitempty"`
	Latitude  *float64 `json:"latitude,omitempty"`
	Longitude *float64 `json:"longitude,omitempty"`
}

type BookingCreate struct {
	// Your own id for the booking. Sending the same one again creates nothing
	// new and answers with the booking already made, so a retry is safe. An id
	// another kind of record holds, or a record outside the key's location, is
	// refused with `request.invalid` on `external_id`; so is the same id sent
	// for a different customer by a key without `bookings:read`.
	ExternalID *string `json:"external_id,omitempty"`
	// Who books: the customer's `id`, or `ext:` followed by your `external_id`.
	// Create the customer first with `PUT /customers/{id}`.
	CustomerID string `json:"customer_id"`
	// Who comes, when it is not the customer who books, such as their son. The
	// team sees the name on the booking, and the records the business asks for
	// are that person's. The confirmation and the payment stay the customer's.
	AttendeeName *string `json:"attendee_name,omitempty"`
	ServiceID    string  `json:"service_id"`
	// Where the business goes. Required when the service's `place` is
	// `customer`, and not read for any other. The zones the business serves
	// bind only what customers book on their own, so check them before booking.
	Visit *BookingCreateVisit `json:"visit,omitempty"`
	// When it starts, in ISO 8601. For a rental by dates, any time of the date
	// it starts on, in the location's time zone: its hours are the rental's
	// own.
	StartsAt string `json:"starts_at"`
	// When it ends. Left out, the service's own duration decides. Not read when
	// `stay_units` is sent. For a rental by dates, any time of the date it ends
	// on: without `stay_unit`, the booking takes the cheapest of the periods it
	// is sold by that goes exactly from one date to the other.
	EndsAt *string `json:"ends_at,omitempty"`
	// How many periods of `stay_unit`, for a rental by dates (the service's
	// `rental_terms`). Left out, they are counted from `starts_at` to `ends_at`
	// and, without an end, it is the fewest the rental takes. Sent for anything
	// else, the booking is refused.
	StayUnits *int64 `json:"stay_units,omitempty"`
	// Which of the periods the rental is sold by: the `unit` of its
	// `rental_terms` or of one in `other_rates`, at that one's price. Left out,
	// it is the rental's own `unit`, or the cheapest that fits when only
	// `ends_at` is sent. Any other, or one sent for a service not rented by
	// dates, is refused. One of: day, night, week, half_month, month.
	StayUnit *string `json:"stay_unit,omitempty"`
	// Who attends it. Required when the service needs a professional.
	ProfessionalID *string `json:"professional_id,omitempty"`
	// The unit it takes, for a service booked by unit. Left out, the first free
	// one is given.
	ResourceID *string `json:"resource_id,omitempty"`
	// A discount code of the business. One that does not exist or no longer
	// applies refuses the booking.
	DiscountCode *string `json:"discount_code,omitempty"`
	// How the customer pays ahead, one of the service's `payment_methods`. A
	// booking with something to pay ahead (the service's `prepayment`, or the
	// deposit the business asks of a customer who missed or moved bookings)
	// then waits as `pending_payment`, and the customer gets the payment
	// request on WhatsApp; one with nothing to pay ahead is confirmed, at that
	// way's price. Left out, the customer pays at the place and the booking is
	// confirmed, but only when nothing has to be paid ahead: a booking that has
	// to be is refused with `booking.rejected`, so leaving this out never skips
	// a prepayment. Where the location takes no payment ahead (the service's
	// `payment_methods` is empty), such a booking is made as `pending_payment`
	// and waits for its payment, which `GET /payments` lists, to be confirmed
	// with `POST /payments/{id}/confirm`. One of: online, online_transfer,
	// bank_transfer.
	PaymentMethod *string `json:"payment_method,omitempty"`
	// For a system the team operates, such as the front desk's: `true` books as
	// the team would in the panel. The minimum notice, the booking window and
	// the records the business requires before booking, which bind only what
	// customers book on their own, are not applied; the deposit asked of a
	// customer who missed or moved bookings is not asked; and `payment_method`
	// can be left out of a booking whose service has a `prepayment`: the
	// customer pays at the place, and the booking waits as `pending_payment`
	// until its payment, which `GET /payments` lists, is confirmed with `POST
	// /payments/{id}/confirm`, as when the team picks paying at the place. The
	// panel has no way to confirm such a booking unpaid, so neither does this.
	// Left out, `false`.
	OverrideRules *bool `json:"override_rules,omitempty"`
}

type BookingGroupRejectedItem struct {
	// The position of the booking in `items`, from 0.
	Index int64 `json:"index"`
	// Why it was not made, in the workspace's language.
	Detail string `json:"detail"`
}

// BookingGroup is several bookings made in one request.
type BookingGroup struct {
	Object string `json:"object"`
	// The bookings made, in the order they were sent.
	Bookings []Booking `json:"bookings"`
	// The bookings that were not made while others of the group were: one that
	// lost its time to someone else just then, or that a rule checked only when
	// it is made refused (its discount code, its payment ahead). The answer is
	// still a 200. Empty almost always.
	Rejected []BookingGroupRejectedItem `json:"rejected"`
}

type BookingGroupCreate struct {
	// The bookings to make, each as `POST /bookings` takes it, for one customer
	// or several.
	Items []BookingCreate `json:"items"`
}

type BookingList struct {
	Object string    `json:"object"`
	Data   []Booking `json:"data"`
	// Send it as `cursor` to read the next page. Null on the last page.
	NextCursor *string `json:"next_cursor"`
}

// PageData returns the items of the page.
func (p *BookingList) PageData() []Booking { return p.Data }

// PageNextCursor returns the cursor of the next page; nil on the last.
func (p *BookingList) PageNextCursor() *string { return p.NextCursor }

// BookingPaymentAmount is what was collected. Left out, it is everything the
// booking still owes.
type BookingPaymentAmount struct {
	Amount   int64  `json:"amount"`
	Currency string `json:"currency"`
}

type BookingPayment struct {
	// How the customer paid. One of: cash, bank_transfer, card, other.
	Method string `json:"method"`
	// What was collected. Left out, it is everything the booking still owes.
	Amount *BookingPaymentAmount `json:"amount,omitempty"`
	// Your id for the payment. Sending the same one again records nothing new,
	// so a retry is safe.
	ExternalID *string `json:"external_id,omitempty"`
	Note       *string `json:"note,omitempty"`
	// Whether the customer gets the receipt on WhatsApp. Left out, the
	// business's own rule decides.
	NotifyCustomer *bool `json:"notify_customer,omitempty"`
}

type BookingRepeatDatesItem struct {
	// A moment in UTC, in ISO 8601.
	StartsAt string `json:"starts_at"`
	// `booked` carries its `booking`; `unavailable` was not booked, and
	// `detail` says why. One of: booked, unavailable.
	Status  string   `json:"status"`
	Booking *Booking `json:"booking"`
	Detail  *string  `json:"detail"`
}

// BookingRepeat is a booking repeated on other dates, date by date.
type BookingRepeat struct {
	Object string `json:"object"`
	// The booking repeated.
	BookingID string `json:"booking_id"`
	// Each date asked for, in order.
	Dates []BookingRepeatDatesItem `json:"dates"`
}

type BookingRepeatCreate struct {
	// For a series: how often it comes back after the booking, always at the
	// same local time. `week` and `two_weeks` keep its weekday; `month` its day
	// of the month, or the last one of a shorter month. Send it with `count`,
	// or send `starts_at` instead. One of: week, two_weeks, month.
	Every *string `json:"every,omitempty"`
	// With `every`: how many bookings to add, the one that is repeated aside.
	// Dates that already passed are skipped, so an old booking repeats from the
	// next date on.
	Count *int64 `json:"count,omitempty"`
	// To book it again at times of your choice, in ISO 8601: one to duplicate
	// the booking, several for dates with no fixed interval. Send it instead of
	// `every` and `count`.
	StartsAt *[]string `json:"starts_at,omitempty"`
	// Who attends the copies. Left out, the same person.
	ProfessionalID *string `json:"professional_id,omitempty"`
	// The unit the copies take. Left out, the same one when the customer
	// chooses the unit of that service, or the first free one when they do not.
	ResourceID *string `json:"resource_id,omitempty"`
	// For a system the team operates: `true` books as the team would in the
	// panel, as in `POST /bookings`. The minimum notice, the booking window and
	// the records the business requires are not applied. Left out, `false`.
	OverrideRules *bool `json:"override_rules,omitempty"`
	// What to do with a date that cannot be booked. Left out or `false`, none
	// is booked and the error's `issues` say which dates and why; `true` books
	// the others and marks that one `unavailable`.
	SkipUnavailable *bool `json:"skip_unavailable,omitempty"`
	// How the customer pays each copy ahead, as in `POST /bookings`: each one
	// with something to pay ahead waits as `pending_payment` with a payment
	// request of its own. One of: online, online_transfer, bank_transfer.
	PaymentMethod *string `json:"payment_method,omitempty"`
	// Your own id for the repetition. Each booking gets it as its
	// `external_id`, followed by `:` and its local start
	// (`SERIE-12:2026-12-08T12:00`), so sending the same dates again answers
	// with the bookings already made.
	ExternalID *string `json:"external_id,omitempty"`
}

type BookingRepeatPreviewDatesItem struct {
	// A moment in UTC, in ISO 8601.
	StartsAt string `json:"starts_at"`
	// A moment in UTC, in ISO 8601.
	EndsAt string `json:"ends_at"`
	// Whether the booking can be repeated then.
	Available bool `json:"available"`
	// Why it cannot: the time is taken, outside the hours or beyond what
	// customers may book. Null when it can.
	Detail *string `json:"detail"`
}

// BookingRepeatPreview is the dates a booking can be repeated on. Nothing is
// booked.
type BookingRepeatPreview struct {
	Object string `json:"object"`
	// The booking repeated.
	BookingID string `json:"booking_id"`
	// Each date asked for, in order.
	Dates []BookingRepeatPreviewDatesItem `json:"dates"`
}

type BookingRepeatPreviewCreate struct {
	// For a series: how often it comes back after the booking, always at the
	// same local time. `week` and `two_weeks` keep its weekday; `month` its day
	// of the month, or the last one of a shorter month. Send it with `count`,
	// or send `starts_at` instead. One of: week, two_weeks, month.
	Every *string `json:"every,omitempty"`
	// With `every`: how many bookings to add, the one that is repeated aside.
	// Dates that already passed are skipped, so an old booking repeats from the
	// next date on.
	Count *int64 `json:"count,omitempty"`
	// To book it again at times of your choice, in ISO 8601: one to duplicate
	// the booking, several for dates with no fixed interval. Send it instead of
	// `every` and `count`.
	StartsAt *[]string `json:"starts_at,omitempty"`
	// Who attends the copies. Left out, the same person.
	ProfessionalID *string `json:"professional_id,omitempty"`
	// The unit the copies take. Left out, the same one when the customer
	// chooses the unit of that service, or the first free one when they do not.
	ResourceID *string `json:"resource_id,omitempty"`
	// For a system the team operates: `true` books as the team would in the
	// panel, as in `POST /bookings`. The minimum notice, the booking window and
	// the records the business requires are not applied. Left out, `false`.
	OverrideRules *bool `json:"override_rules,omitempty"`
}

type BookingReschedule struct {
	// When it starts now, in ISO 8601. The booking keeps its length. A rental
	// by dates moves to that date, in the location's time zone, and keeps its
	// hours too.
	StartsAt string `json:"starts_at"`
	// Who attends it now. Left out, the same person.
	ProfessionalID *string `json:"professional_id,omitempty"`
	// The unit it takes now. Left out, the same one.
	ResourceID *string `json:"resource_id,omitempty"`
	// Whether the customer is told on WhatsApp. Left out, they are.
	NotifyCustomer *bool `json:"notify_customer,omitempty"`
}

type BookingSettingsOpeningHoursItem struct {
	// The day of the week, from 0 (Sunday) to 6 (Saturday).
	DayOfWeek int64 `json:"day_of_week"`
	// When it opens, as `HH:MM` in the location's time zone.
	StartTime string `json:"start_time"`
	// When it closes, as `HH:MM` in the location's time zone.
	EndTime string `json:"end_time"`
}

// BookingSettings is the rules a location takes bookings by. Free times and new
// bookings already follow them.
type BookingSettings struct {
	Object     string `json:"object"`
	LocationID string `json:"location_id"`
	// The location's time zone, which its hours are read in.
	Timezone string `json:"timezone"`
	// When the location is usually open each week. An hours change (`GET
	// /hours-changes`) replaces it on its dates. A professional or a unit with
	// hours of their own follows those instead, kept inside an hours change of
	// the location on its dates.
	OpeningHours []BookingSettingsOpeningHoursItem `json:"opening_hours"`
	// How many days ahead a booking can be made: today and this many days after
	// it. Null: no limit.
	BookingWindowDays *int64 `json:"booking_window_days"`
	// How long before it starts a time can still be booked. 0: any time that
	// has not passed.
	MinNoticeMinutes int64 `json:"min_notice_minutes"`
	// Whether a time the customer picks in the chat waits for their
	// confirmation before it is booked. A booking made through the API is
	// booked at once.
	ConfirmationRequired bool `json:"confirmation_required"`
	// How many bookings of services without a professional or a unit may
	// overlap at the location.
	ConcurrentLimit int64 `json:"concurrent_limit"`
}

// CashShift is a shift of the counter's till, from the cash it opened with to
// the cash counted at its close.
type CashShift struct {
	ID         string `json:"id"`
	Object     string `json:"object"`
	LocationID string `json:"location_id"`
	// `open` while the till is taking money, `closed` once its cash was
	// counted. One of: open, closed.
	Status string `json:"status"`
	// A moment in UTC, in ISO 8601.
	OpenedAt string `json:"opened_at"`
	// Who opened the till, by their name in the workspace.
	OpenedBy *string `json:"opened_by"`
	ClosedAt *string `json:"closed_at"`
	ClosedBy *string `json:"closed_by"`
	// The cash the till started with.
	OpeningCash Money `json:"opening_cash"`
	// What the location was paid during the shift, one per thing paid: the
	// counter's sales and charges, and the fees, bookings or classes recorded
	// in cash, by card or otherwise, from the panel or through this API. A
	// transfer recorded outside the counter is not in it: it is in the bank,
	// not the drawer.
	SalesCount int64 `json:"sales_count"`
	// What those payments took, every way of paying together.
	SalesTotal Money `json:"sales_total"`
	// The cash there should be: opening cash, cash taken and cash added, less
	// cash taken out. While open, as it is now.
	ExpectedCash Money `json:"expected_cash"`
	// The cash counted when the till was closed.
	CountedCash *Money `json:"counted_cash"`
	// Counted less expected: above zero there was more cash than there should
	// be, below zero less.
	Difference *Money `json:"difference"`
	// What the team wrote when closing, such as why cash was missing.
	Notes *string `json:"notes"`
}

type CashShiftDetailByMethodItem struct {
	// One of: cash, bank_transfer, card, other, mercado_pago, cresium, stripe.
	Method string `json:"method"`
	Amount Money  `json:"amount"`
}

type CashShiftDetailByOriginItem struct {
	// What was paid: `sale` a counter sale, `order` an order placed elsewhere,
	// `appointment` a booking, `rental` a rented resource, `class` a class,
	// `membership` a membership fee, `other` a payment asked for on its own.
	// One of: sale, order, appointment, rental, class, membership, other.
	Origin string `json:"origin"`
	Amount Money  `json:"amount"`
	// How many things were paid.
	Count int64 `json:"count"`
}

type CashShiftDetailMovementsItem struct {
	ID string `json:"id"`
	// One of: in, out.
	Kind   string `json:"kind"`
	Amount Money  `json:"amount"`
	Reason string `json:"reason"`
	// A moment in UTC, in ISO 8601.
	CreatedAt string `json:"created_at"`
}

// CashShiftDetail is a till shift with what it took by each way of paying and
// by what it paid, and the cash moved by hand.
type CashShiftDetail struct {
	ID         string `json:"id"`
	Object     string `json:"object"`
	LocationID string `json:"location_id"`
	// `open` while the till is taking money, `closed` once its cash was
	// counted. One of: open, closed.
	Status string `json:"status"`
	// A moment in UTC, in ISO 8601.
	OpenedAt string `json:"opened_at"`
	// Who opened the till, by their name in the workspace.
	OpenedBy *string `json:"opened_by"`
	ClosedAt *string `json:"closed_at"`
	ClosedBy *string `json:"closed_by"`
	// The cash the till started with.
	OpeningCash Money `json:"opening_cash"`
	// What the location was paid during the shift, one per thing paid: the
	// counter's sales and charges, and the fees, bookings or classes recorded
	// in cash, by card or otherwise, from the panel or through this API. A
	// transfer recorded outside the counter is not in it: it is in the bank,
	// not the drawer.
	SalesCount int64 `json:"sales_count"`
	// What those payments took, every way of paying together.
	SalesTotal Money `json:"sales_total"`
	// The cash there should be: opening cash, cash taken and cash added, less
	// cash taken out. While open, as it is now.
	ExpectedCash Money `json:"expected_cash"`
	// The cash counted when the till was closed.
	CountedCash *Money `json:"counted_cash"`
	// Counted less expected: above zero there was more cash than there should
	// be, below zero less.
	Difference *Money `json:"difference"`
	// What the team wrote when closing, such as why cash was missing.
	Notes *string `json:"notes"`
	// What the shift took by each way of paying: as it was counted once closed,
	// as it is now while open. `mercado_pago`, `cresium` and `stripe` are
	// payments the buyer made live on screen through the business's Mercado
	// Pago, Cresium or Stripe account (QR, checkout link, CVU transfer); they
	// never count as cash in the drawer.
	ByMethod []CashShiftDetailByMethodItem `json:"by_method"`
	// What the shift took by what it paid: as it was counted once closed, as it
	// is now while open.
	ByOrigin []CashShiftDetailByOriginItem `json:"by_origin"`
	// Cash the team added by hand.
	CashIn Money `json:"cash_in"`
	// Cash the team took out by hand.
	CashOut Money `json:"cash_out"`
	// Cash added or taken out by hand, newest first.
	Movements []CashShiftDetailMovementsItem `json:"movements"`
}

type CashShiftList struct {
	Object string      `json:"object"`
	Data   []CashShift `json:"data"`
	// Send it as `cursor` to read the next page. Null on the last page.
	NextCursor *string `json:"next_cursor"`
}

// PageData returns the items of the page.
func (p *CashShiftList) PageData() []CashShift { return p.Data }

// PageNextCursor returns the cursor of the next page; nil on the last.
func (p *CashShiftList) PageNextCursor() *string { return p.NextCursor }

// Category is a group of products in a location's catalog.
type Category struct {
	ID          string  `json:"id"`
	Object      string  `json:"object"`
	LocationID  string  `json:"location_id"`
	Name        string  `json:"name"`
	Description *string `json:"description"`
	// Whether the catalog still lists it.
	Active bool `json:"active"`
	// Where the business put it in the catalog, lowest first.
	Position int64 `json:"position"`
	// A moment in UTC, in ISO 8601.
	CreatedAt string `json:"created_at"`
	// A moment in UTC, in ISO 8601.
	UpdatedAt string `json:"updated_at"`
}

type CategoryList struct {
	Object string     `json:"object"`
	Data   []Category `json:"data"`
	// Send it as `cursor` to read the next page. Null on the last page.
	NextCursor *string `json:"next_cursor"`
}

// PageData returns the items of the page.
func (p *CategoryList) PageData() []Category { return p.Data }

// PageNextCursor returns the cursor of the next page; nil on the last.
func (p *CategoryList) PageNextCursor() *string { return p.NextCursor }

type CheckInCustomer struct {
	ID         string  `json:"id"`
	ExternalID *string `json:"external_id"`
	Name       *string `json:"name"`
	Phone      *string `json:"phone"`
}

// CheckIn is one entry of a customer to a location.
type CheckIn struct {
	ID         string `json:"id"`
	Object     string `json:"object"`
	LocationID string `json:"location_id"`
	// `valid` came in with their membership; `override` was let in by the team
	// though the door refused; `voided` was set aside and never counted. One
	// of: valid, override, voided.
	Status   string          `json:"status"`
	Customer CheckInCustomer `json:"customer"`
	// The membership the visit counts on, when there is one.
	MembershipID   *string `json:"membership_id"`
	AccessCheckID  *string `json:"access_check_id"`
	OverrideReason *string `json:"override_reason"`
	// A moment in UTC, in ISO 8601.
	CheckedInAt string `json:"checked_in_at"`
}

type CheckInCreate struct {
	// The `id` of the access check that let them in.
	AccessCheckID string `json:"access_check_id"`
	// Why someone the door refused is let in anyway. Required for a check that
	// was not `allowed`; such a check-in spends no visit.
	OverrideReason *string `json:"override_reason,omitempty"`
}

type CheckInList struct {
	Object string    `json:"object"`
	Data   []CheckIn `json:"data"`
	// Send it as `cursor` to read the next page. Null on the last page.
	NextCursor *string `json:"next_cursor"`
}

// PageData returns the items of the page.
func (p *CheckInList) PageData() []CheckIn { return p.Data }

// PageNextCursor returns the cursor of the next page; nil on the last.
func (p *CheckInList) PageNextCursor() *string { return p.NextCursor }

type ClassCancel struct {
	// Why it is cancelled. Everyone enrolled reads it.
	Reason string `json:"reason"`
	// Whether everyone enrolled is told on WhatsApp. Left out, they are.
	NotifyCustomers *bool `json:"notify_customers,omitempty"`
	// Whether every member with a fixed slot in it keeps the class to make up
	// another day. Left out, they do.
	Makeups *bool `json:"makeups,omitempty"`
}

type ClassList struct {
	Object string         `json:"object"`
	Data   []ClassSession `json:"data"`
	// Send it as `cursor` to read the next page. Null on the last page.
	NextCursor *string `json:"next_cursor"`
}

// PageData returns the items of the page.
func (p *ClassList) PageData() []ClassSession { return p.Data }

// PageNextCursor returns the cursor of the next page; nil on the last.
func (p *ClassList) PageNextCursor() *string { return p.NextCursor }

type ClassScheduleService struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type ClassScheduleProfessional struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// ClassSchedule is a class's weekly schedule: the days and time it runs. Its
// classes are written ahead from it, and members keep their fixed days on it.
type ClassSchedule struct {
	ID           string                     `json:"id"`
	Object       string                     `json:"object"`
	LocationID   string                     `json:"location_id"`
	Service      ClassScheduleService       `json:"service"`
	Professional *ClassScheduleProfessional `json:"professional"`
	// The days it runs, from 0 (Sunday) to 6 (Saturday).
	Weekdays []int64 `json:"weekdays"`
	// When it starts, as `HH:MM` in `timezone`.
	StartTime       string `json:"start_time"`
	DurationMinutes int64  `json:"duration_minutes"`
	Capacity        int64  `json:"capacity"`
	Timezone        string `json:"timezone"`
	StartsOn        string `json:"starts_on"`
	// The last day it runs. Null while it has no end.
	EndsOn *string `json:"ends_on"`
	// One of: active, ended.
	Status string `json:"status"`
	// When its next class starts. Null when none is ahead.
	NextClassAt *string `json:"next_class_at"`
	// A moment in UTC, in ISO 8601.
	UpdatedAt string `json:"updated_at"`
}

type ClassScheduleList struct {
	Object string          `json:"object"`
	Data   []ClassSchedule `json:"data"`
	// Send it as `cursor` to read the next page. Null on the last page.
	NextCursor *string `json:"next_cursor"`
}

// PageData returns the items of the page.
func (p *ClassScheduleList) PageData() []ClassSchedule { return p.Data }

// PageNextCursor returns the cursor of the next page; nil on the last.
func (p *ClassScheduleList) PageNextCursor() *string { return p.NextCursor }

type ClassServiceScheduledPrice struct {
	Price Money `json:"price"`
	// The day it holds from, as `YYYY-MM-DD` in the location's time zone.
	EffectiveOn string `json:"effective_on"`
}

type ClassServiceProfessionalsItem struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// ClassService is a group class of the catalog, with what a seat costs.
type ClassService struct {
	ID         string `json:"id"`
	Object     string `json:"object"`
	LocationID string `json:"location_id"`
	Name       string `json:"name"`
	// Other names customers use for it; the WhatsApp assistant understands them
	// and its search finds it by them. Up to 8, 40 characters each.
	AlternateNames  []string `json:"alternate_names"`
	Description     *string  `json:"description"`
	DurationMinutes *int64   `json:"duration_minutes"`
	// How many people a session takes, unless one says otherwise.
	Capacity *int64 `json:"capacity"`
	// What a single class costs today.
	Price Money `json:"price"`
	// What a trial class costs. Null when the class offers none.
	TrialPrice *Money `json:"trial_price"`
	// The next list price the business scheduled, which a class for that day or
	// later already costs. Null when none is scheduled.
	ScheduledPrice *ClassServiceScheduledPrice `json:"scheduled_price"`
	// Whether a session must have someone assigned to give it.
	RequiresProfessional bool `json:"requires_professional"`
	// Who can give the class.
	Professionals []ClassServiceProfessionalsItem `json:"professionals"`
	// Whether the business still offers it.
	Active bool `json:"active"`
}

type ClassServiceList struct {
	Object string         `json:"object"`
	Data   []ClassService `json:"data"`
	// Send it as `cursor` to read the next page. Null on the last page.
	NextCursor *string `json:"next_cursor"`
}

// PageData returns the items of the page.
func (p *ClassServiceList) PageData() []ClassService { return p.Data }

// PageNextCursor returns the cursor of the next page; nil on the last.
func (p *ClassServiceList) PageNextCursor() *string { return p.NextCursor }

// ClassSessionService is the class that is given, as the catalog names it.
type ClassSessionService struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type ClassSessionProfessional struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// ClassSessionSeats is how full the class is right now.
type ClassSessionSeats struct {
	Capacity int64 `json:"capacity"`
	// Seats nobody else can take: people enrolled, and seats members keep with
	// their fixed schedule.
	Taken int64 `json:"taken"`
	// People in line for a seat that frees up.
	Waitlisted int64 `json:"waitlisted"`
	// Seats one more person can still take.
	Available int64 `json:"available"`
}

// ClassSession is one session of a group class, on a date, with its seats.
type ClassSession struct {
	ID         string `json:"id"`
	Object     string `json:"object"`
	LocationID string `json:"location_id"`
	// `scheduled` is on; `canceled` will not happen. One of: scheduled,
	// canceled.
	Status string `json:"status"`
	// The class that is given, as the catalog names it.
	Service ClassSessionService `json:"service"`
	// Who gives it, when someone is assigned.
	Professional *ClassSessionProfessional `json:"professional"`
	// A moment in UTC, in ISO 8601.
	StartsAt string `json:"starts_at"`
	// A moment in UTC, in ISO 8601.
	EndsAt string `json:"ends_at"`
	// The weekly schedule the class comes from (`GET /class-schedules`). Null
	// for a class added on its own.
	ScheduleID *string `json:"schedule_id"`
	// What one seat costs that day, taken as a single class (`kind: single`).
	Price Money `json:"price"`
	// What a trial class costs, when the class offers one. Null when it does
	// not.
	TrialPrice *Money `json:"trial_price"`
	// How full the class is right now.
	Seats ClassSessionSeats `json:"seats"`
	// A moment in UTC, in ISO 8601.
	CreatedAt string `json:"created_at"`
	// A moment in UTC, in ISO 8601.
	UpdatedAt  string  `json:"updated_at"`
	CanceledAt *string `json:"canceled_at"`
}

type ConversationCustomer struct {
	ID         string  `json:"id"`
	ExternalID *string `json:"external_id"`
	Name       *string `json:"name"`
	Phone      *string `json:"phone"`
}

// ConversationContact is who the business is talking to.
type ConversationContact struct {
	// How the panel names the chat: the name the business saved the contact
	// under, else the customer's name, their WhatsApp profile name or their
	// number.
	Name string `json:"name"`
	// In E.164 format. Null when WhatsApp hides it.
	Phone *string `json:"phone"`
}

type ConversationHeldBy struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type ConversationResponsible struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type ConversationLabelsItem struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Color string `json:"color"`
}

// Conversation is a contact's WhatsApp chat with the business as the panel's
// inbox lists it: who has it and whether it waits for a person. What was said
// is under its messages.
type Conversation struct {
	ID         string `json:"id"`
	Object     string `json:"object"`
	LocationID string `json:"location_id"`
	// The customer the contact is. Null while they are not one yet.
	Customer *ConversationCustomer `json:"customer"`
	// Who the business is talking to.
	Contact ConversationContact `json:"contact"`
	// `automated` while the assistant answers, `handoff` once it is the team's
	// (the assistant asked for a person, or someone took it), and `resolved`
	// after the team closed it. A resolved conversation the customer writes to
	// again is `automated` again. One of: automated, handoff, resolved.
	Status string `json:"status"`
	// Who answers the customer right now. `team` while a person holds the
	// conversation, and always where the assistant is switched off. One of:
	// assistant, team.
	HandledBy string `json:"handled_by"`
	// The person of the team who took the conversation in the panel. Null when
	// nobody did.
	HeldBy *ConversationHeldBy `json:"held_by"`
	// Until when the assistant stays out of the conversation; it moves on with
	// each reply of the team. Null when there is no hold.
	HoldUntil *string `json:"hold_until"`
	// Why the conversation waits for a person nobody has taken yet: the
	// customer `requested` one, a `failure` on our side, they tapped to
	// `reschedule` or `cancel` while a person had the chat, or what they asked
	// went `unanswered`. Null otherwise. One of: requested, failure,
	// reschedule, cancel, unanswered.
	HandoffReason *string `json:"handoff_reason"`
	// Who follows the case until it is resolved. Unlike `held_by`, it does not
	// end with the hold.
	Responsible *ConversationResponsible `json:"responsible"`
	// The labels the team put on the contact.
	Labels []ConversationLabelsItem `json:"labels"`
	// How many of the customer's messages the person who created the API key
	// has not read in the panel yet, up to 100. Null inside an event, which
	// nobody in particular reads.
	Unread *int64 `json:"unread"`
	// Whether the customer wrote in the last 24 hours. Only then does WhatsApp
	// take a free-text message, so only then can one be sent here.
	ServiceWindowOpen bool `json:"service_window_open"`
	// When that window closes. Null when it is closed.
	ServiceWindowClosesAt *string `json:"service_window_closes_at"`
	// When the conversation last moved.
	LastMessageAt string `json:"last_message_at"`
	// Who sent the last message, when it is known. One of: customer, assistant,
	// team.
	LastMessageFrom *string `json:"last_message_from"`
}

type ConversationList struct {
	Object string         `json:"object"`
	Data   []Conversation `json:"data"`
	// Send it as `cursor` to read the next page. Null on the last page.
	NextCursor *string `json:"next_cursor"`
}

// PageData returns the items of the page.
func (p *ConversationList) PageData() []Conversation { return p.Data }

// PageNextCursor returns the cursor of the next page; nil on the last.
func (p *ConversationList) PageNextCursor() *string { return p.NextCursor }

type CustomerDocument struct {
	Type   string `json:"type"`
	Number string `json:"number"`
}

// Customer is someone the business serves.
type Customer struct {
	ID     string `json:"id"`
	Object string `json:"object"`
	// Your own id for the customer. Unique in the workspace. Use it to address
	// the customer as `ext:<external_id>`.
	ExternalID *string `json:"external_id"`
	Name       *string `json:"name"`
	// In E.164 format.
	Phone *string `json:"phone"`
	Email *string `json:"email"`
	// The customer's identity document, when known.
	Document       *CustomerDocument `json:"document"`
	DefaultAddress *string           `json:"default_address"`
	// Whether the customer asked to stop receiving automated WhatsApp messages.
	WhatsappOptedOut bool `json:"whatsapp_opted_out"`
	// Where the customer came from: they wrote on WhatsApp, the team added them
	// in the panel (`dashboard`) or at the counter for a delivery, a
	// spreadsheet import, this API, or Wonkka itself. One of: whatsapp,
	// dashboard, counter, import, api, system.
	Source string `json:"source"`
	// Whether the customer can still take a trial class (`kind: trial`), where
	// a class offers one: they have not taken theirs and were never a member.
	TrialClassAvailable bool `json:"trial_class_available"`
	// A moment in UTC, in ISO 8601.
	CreatedAt string `json:"created_at"`
	// A moment in UTC, in ISO 8601.
	UpdatedAt string `json:"updated_at"`
}

type CustomerInsightsUnpaid struct {
	// How many past operations are still owed.
	Count int64 `json:"count"`
	Total Money `json:"total"`
}

// CustomerInsights is what a location knows about a customer from their
// history, as the panel's customer sheet shows it.
type CustomerInsights struct {
	Object     string `json:"object"`
	CustomerID string `json:"customer_id"`
	// The location these figures were counted at.
	LocationID string `json:"location_id"`
	// Where the customer stands: `first_visit` has not come yet, `new` came a
	// few times, `regular` keeps coming, and `lapsed` has been away for longer
	// than they usually are. One of: first_visit, new, regular, lapsed.
	Segment string `json:"segment"`
	// Whether Wonkka's automatic WhatsApp messages reach the customer at this
	// location: `reachable`; `no_phone`; `opted_out`, they asked not to be
	// written to; `not_allowed`, the business limited who the assistant talks
	// to and they are left out; `automations_off`, the assistant is switched
	// off. One of: reachable, no_phone, opted_out, not_allowed,
	// automations_off.
	WhatsappStatus string `json:"whatsapp_status"`
	// Bookings, rentals and classes that already started and the customer kept.
	Visits int64 `json:"visits"`
	// Visits the customer was marked absent from.
	NoShows int64 `json:"no_shows"`
	// Bookings and classes that were cancelled, by anyone.
	Canceled int64 `json:"canceled"`
	// The share of started visits the customer came to, from 0 to 1. Null
	// before any.
	AttendanceRate *float64 `json:"attendance_rate"`
	// What the customer paid the location so far.
	Spent Money `json:"spent"`
	// Past operations with a price and no payment recorded. Null when nothing
	// is owed, or the location does not record payments.
	Unpaid       *CustomerInsightsUnpaid `json:"unpaid"`
	FirstVisitAt *string                 `json:"first_visit_at"`
	LastVisitAt  *string                 `json:"last_visit_at"`
	// When their next booking, rental or class starts. Null when none is ahead.
	NextVisitAt *string `json:"next_visit_at"`
	// Null until the customer came at least twice.
	AverageDaysBetweenVisits *float64 `json:"average_days_between_visits"`
}

type CustomerList struct {
	Object string     `json:"object"`
	Data   []Customer `json:"data"`
	// Send it as `cursor` to read the next page. Null on the last page.
	NextCursor *string `json:"next_cursor"`
}

// PageData returns the items of the page.
func (p *CustomerList) PageData() []Customer { return p.Data }

// PageNextCursor returns the cursor of the next page; nil on the last.
func (p *CustomerList) PageNextCursor() *string { return p.NextCursor }

type CustomerLoyaltyCardsItemRewardsItem struct {
	Code string `json:"code"`
	// `reserved` is held by a purchase waiting for its payment; `voided` was
	// taken back by the business. One of: available, reserved, redeemed,
	// expired, voided.
	Status    string  `json:"status"`
	ExpiresAt *string `json:"expires_at"`
}

type CustomerLoyaltyCardsItem struct {
	ProgramID      string `json:"program_id"`
	ProgramName    string `json:"program_name"`
	Stamps         int64  `json:"stamps"`
	StampsRequired int64  `json:"stamps_required"`
	// Its rewards: each is a personal discount code, good at any checkout that
	// takes a code (`discount_code` when quoting or creating an order).
	Rewards []CustomerLoyaltyCardsItemRewardsItem `json:"rewards"`
}

type CustomerLoyalty struct {
	Object     string                     `json:"object"`
	CustomerID string                     `json:"customer_id"`
	Cards      []CustomerLoyaltyCardsItem `json:"cards"`
}

// CustomerNotes is what the team keeps written about a customer. Private to the
// team: never shown to the customer or to the assistant.
type CustomerNotes struct {
	Object     string `json:"object"`
	CustomerID string `json:"customer_id"`
	// Null when the team keeps none.
	Notes *string `json:"notes"`
}

type CustomerNotesWrite struct {
	// The notes as they should read from now on: they replace what was there.
	// `null` or an empty text clears them.
	Notes *string `json:"notes"`
}

// CustomerRecordCustomer is whose it is. Their name and phone are read from
// `GET /customers/{id}`, with its own scope.
type CustomerRecordCustomer struct {
	ID         string  `json:"id"`
	ExternalID *string `json:"external_id"`
}

// CustomerRecordType is the record type.
type CustomerRecordType struct {
	ID string `json:"id"`
	// What the business calls it. Null when the type is `restricted`.
	Name *string `json:"name"`
	// Whether only some of the team may read its records. Its name then stays
	// out of the API.
	Restricted bool `json:"restricted"`
}

// CustomerRecord is that a customer has a record: which, from when and until
// when. What it says, its files and its signature are never part of the API.
type CustomerRecord struct {
	ID         string `json:"id"`
	Object     string `json:"object"`
	LocationID string `json:"location_id"`
	// Whose it is. Their name and phone are read from `GET /customers/{id}`,
	// with its own scope.
	Customer CustomerRecordCustomer `json:"customer"`
	// Who it is about, when it is someone the customer books for, such as their
	// son. Null: the customer themselves.
	AttendeeName *string `json:"attendee_name"`
	// The record type.
	Type CustomerRecordType `json:"type"`
	// The visit it was written for, when there is one.
	BookingID *string `json:"booking_id"`
	// One of: valid, expiring, expired.
	Standing string `json:"standing"`
	// Whether it was signed. A signed record never changes.
	Signed bool `json:"signed"`
	// Whether the customer filled it in from a link.
	FilledByCustomer bool `json:"filled_by_customer"`
	// The date on the record.
	RecordedAt string `json:"recorded_at"`
	// When it stops being valid. Null: never.
	ExpiresAt *string `json:"expires_at"`
	// A moment in UTC, in ISO 8601.
	CreatedAt string `json:"created_at"`
}

type CustomerRecordList struct {
	Object string           `json:"object"`
	Data   []CustomerRecord `json:"data"`
	// Send it as `cursor` to read the next page. Null on the last page.
	NextCursor *string `json:"next_cursor"`
}

// PageData returns the items of the page.
func (p *CustomerRecordList) PageData() []CustomerRecord { return p.Data }

// PageNextCursor returns the cursor of the next page; nil on the last.
func (p *CustomerRecordList) PageNextCursor() *string { return p.NextCursor }

// CustomerRecordStandingTypesItemType is the record type.
type CustomerRecordStandingTypesItemType struct {
	ID string `json:"id"`
	// What the business calls it. Null when the type is `restricted`.
	Name *string `json:"name"`
	// Whether only some of the team may read its records. Its name then stays
	// out of the API.
	Restricted bool `json:"restricted"`
}

type CustomerRecordStandingTypesItemOpenRequest struct {
	ID string `json:"id"`
	// A moment in UTC, in ISO 8601.
	CreatedAt string `json:"created_at"`
	// A moment in UTC, in ISO 8601.
	ExpiresAt string `json:"expires_at"`
}

type CustomerRecordStandingTypesItem struct {
	// The record type.
	Type CustomerRecordStandingTypesItemType `json:"type"`
	// Whether a booking or the door asks for it.
	Required bool `json:"required"`
	// `missing`: never given. `valid`. `expiring`: valid, with 15 days or less
	// left. `expired`. Null for a type written on each visit, which nobody
	// owes. One of: missing, valid, expiring, expired.
	Standing *string `json:"standing"`
	// When the one that lasts longest stops being valid, or stopped. Null when
	// there is none or it never expires.
	ExpiresAt *string `json:"expires_at"`
	// The link the customer has and did not answer yet, if any. `POST
	// /record-requests` gives its `url` again.
	OpenRequest *CustomerRecordStandingTypesItemOpenRequest `json:"open_request"`
}

// CustomerRecordStanding is how a customer stands with each record the business
// keeps.
type CustomerRecordStanding struct {
	Object     string `json:"object"`
	CustomerID string `json:"customer_id"`
	// Who it is about, when it is someone the customer books for, such as their
	// son. Null: the customer themselves.
	AttendeeName *string                           `json:"attendee_name"`
	LocationID   string                            `json:"location_id"`
	Types        []CustomerRecordStandingTypesItem `json:"types"`
}

type CustomerWriteDocument struct {
	Type   *string `json:"type,omitempty"`
	Number string  `json:"number"`
}

type CustomerWrite struct {
	Name Nullable[string] `json:"name,omitempty"`
	// In E.164 format.
	Phone          Nullable[string]                `json:"phone,omitempty"`
	Email          Nullable[string]                `json:"email,omitempty"`
	Document       Nullable[CustomerWriteDocument] `json:"document,omitempty"`
	DefaultAddress Nullable[string]                `json:"default_address,omitempty"`
	// Send `true` to record that the customer asked not to be written to:
	// Wonkka stops its automatic WhatsApp messages to them. It cannot be
	// cleared here: writing again is the customer's own decision.
	WhatsappOptedOut *bool `json:"whatsapp_opted_out,omitempty"`
}

type DeliveryOptionsZonesItem struct {
	// Send it as `fulfillment.delivery_zone_id`.
	ID   string `json:"id"`
	Name string `json:"name"`
	// The zone's own delivery fee. Null when it has none and the general fee
	// applies.
	Fee *Money `json:"fee"`
}

type DeliveryOptionsSlotsItem struct {
	// Send it as `fulfillment.delivery_slot_id`.
	ID   string `json:"id"`
	Name string `json:"name"`
	// A moment in UTC, in ISO 8601.
	StartsAt string `json:"starts_at"`
	// A moment in UTC, in ISO 8601.
	EndsAt string `json:"ends_at"`
	// What a delivery in it costs, for the zone asked about. Null when the slot
	// does not go to that zone.
	Fee *Money `json:"fee"`
	// Deliveries it takes that day. Null is no limit.
	Capacity *int64 `json:"capacity"`
	// Deliveries already in it.
	Booked int64 `json:"booked"`
	// `open` takes the order. `full` reached its limit. `over` already ended.
	// `closed`: the business is closed then. `not_here`: it does not go to that
	// zone. `closed_for_orders`: too close to its start. One of: open, full,
	// over, closed, not_here, closed_for_orders.
	Status string `json:"status"`
}

// DeliveryOptions is where and when a location delivers.
type DeliveryOptions struct {
	Object     string `json:"object"`
	LocationID string `json:"location_id"`
	// The day the slots are read for. Null when the business has no delivery
	// slots.
	Date *string `json:"date"`
	// The location's time zone, which `date` is read in.
	Timezone string `json:"timezone"`
	// The zones the business delivers to. Empty when it drew none.
	Zones []DeliveryOptionsZonesItem `json:"zones"`
	// The delivery slots that run that day, earliest first. Empty when the
	// business delivers at any time.
	Slots []DeliveryOptionsSlotsItem `json:"slots"`
}

type DiningSettingsCover struct {
	Name  string  `json:"name"`
	Price Money   `json:"price"`
	Note  *string `json:"note"`
}

type DiningSettingsTips struct {
	// Whether a tip is suggested when a table is charged.
	Suggested bool `json:"suggested"`
	// The percentages suggested, none of them chosen.
	Percents []int64 `json:"percents"`
	// The least a tip must be, where the country's law sets one: a payment with
	// less is refused. Null elsewhere.
	MinimumPercent *int64 `json:"minimum_percent"`
}

type DiningSettingsKitchen struct {
	Open bool `json:"open"`
	// When it stops taking orders, or takes them again. Null when that is not
	// known.
	ChangesAt *string `json:"changes_at"`
}

type DiningSettingsWaitersItem struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type DiningSettingsAreasItem struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Outdoors bool   `json:"outdoors"`
	Covered  bool   `json:"covered"`
	Heated   bool   `json:"heated"`
	// Whether a customer may ask to sit there.
	Bookable bool `json:"bookable"`
}

type DiningSettingsReservations struct {
	// Whether customers can reserve a table.
	Enabled bool `json:"enabled"`
	// How long a table is kept for whoever reserved it.
	DurationMinutes int64 `json:"duration_minutes"`
	// The largest group that reserves on its own; the team arranges a bigger
	// one.
	MaxGuests int64 `json:"max_guests"`
	// How long before it a time can still be reserved.
	NoticeMinutes int64 `json:"notice_minutes"`
	// How many days ahead a table can be reserved.
	DaysAhead int64 `json:"days_ahead"`
	// What the business asks per person to keep a table, taken off the bill.
	// Null when it asks nothing.
	DepositPerGuest *Money `json:"deposit_per_guest"`
	// A customer who cancels this many hours before gets the deposit back.
	// Null: it is not returned.
	RefundHours *int64 `json:"refund_hours"`
}

// DiningSettings is how a location's dining room works.
type DiningSettings struct {
	Object     string `json:"object"`
	LocationID string `json:"location_id"`
	// The location's time zone, which its hours are read in.
	Timezone string `json:"timezone"`
	// What each person who pays it is charged with a table's first order. Null
	// when none is charged. Wonkka adds it by itself: never send it as an item.
	Cover *DiningSettingsCover `json:"cover"`
	// Whether an order a diner sends from the table's QR is paid before it goes
	// to the kitchen.
	PayAhead bool               `json:"pay_ahead"`
	Tips     DiningSettingsTips `json:"tips"`
	// Whether the kitchen takes orders now. Null when it keeps no hours of its
	// own.
	Kitchen *DiningSettingsKitchen `json:"kitchen"`
	// Who serves tables, for a bill and its tips.
	Waiters []DiningSettingsWaitersItem `json:"waiters"`
	// The parts of the room with tables.
	Areas        []DiningSettingsAreasItem  `json:"areas"`
	Reservations DiningSettingsReservations `json:"reservations"`
}

type DiningTableFloor struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type DiningTableArea struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// DiningTable is a table of the dining room.
type DiningTable struct {
	ID         string `json:"id"`
	Object     string `json:"object"`
	LocationID string `json:"location_id"`
	// Its name or number, as the team and its QR say it.
	Name string `json:"name"`
	// How many people it sits.
	Seats int64            `json:"seats"`
	Floor DiningTableFloor `json:"floor"`
	// The part of the room it is in: a zone, the bar, or its floor when it is
	// in none. Null when nothing says.
	Area *DiningTableArea `json:"area"`
	// What it needs now, the most urgent first: `new_order` has an order nobody
	// accepted, `calling` asked for someone, `bill_requested` asked for the
	// bill, `ready` has dishes to bring, `taken` is in use and needs nothing,
	// and `free` has no open bill. One of: free, taken, new_order, calling,
	// bill_requested, ready.
	Status string `json:"status"`
	// Its open bill. Null while it is free.
	BillID *string `json:"bill_id"`
	// The next reservation the team gave this table, when it is within three
	// hours.
	NextReservationID *string `json:"next_reservation_id"`
	// The digital menu for this table, which its QR opens: an order sent from
	// it goes on the table's bill. Null when the business has no site.
	MenuURL *string `json:"menu_url"`
}

type DiningTableList struct {
	Object string        `json:"object"`
	Data   []DiningTable `json:"data"`
	// Send it as `cursor` to read the next page. Null on the last page.
	NextCursor *string `json:"next_cursor"`
}

// PageData returns the items of the page.
func (p *DiningTableList) PageData() []DiningTable { return p.Data }

// PageNextCursor returns the cursor of the next page; nil on the last.
func (p *DiningTableList) PageNextCursor() *string { return p.NextCursor }

type DiscountCodeDiscount struct {
	// One of: percentage, fixed.
	Type string `json:"type"`
	// The share taken off, for `percentage`: 10 is 10%.
	Percent *float64 `json:"percent"`
	// The amount taken off the order, for `fixed`.
	Amount *Money `json:"amount"`
}

// DiscountCode is a code a customer types to get a discount.
type DiscountCode struct {
	ID     string `json:"id"`
	Object string `json:"object"`
	// What the customer types, in upper case.
	Code        string  `json:"code"`
	Description *string `json:"description"`
	// Only an `active` code can be used. One of: draft, active, inactive,
	// archived.
	Status   string               `json:"status"`
	Discount DiscountCodeDiscount `json:"discount"`
	// The most it takes off one order; null is no cap.
	MaxDiscount *Money `json:"max_discount"`
	// What the order must add up to; null is any amount.
	MinSubtotal *Money  `json:"min_subtotal"`
	StartsAt    *string `json:"starts_at"`
	EndsAt      *string `json:"ends_at"`
	// How many times it can be used in all; null is no limit.
	MaxUses            *int64 `json:"max_uses"`
	MaxUsesPerCustomer *int64 `json:"max_uses_per_customer"`
	// Purchases that were confirmed with it.
	Uses int64 `json:"uses"`
	// `all` is anyone, `first_purchase` only who never bought, and `selected`
	// the customers the business picked. One of: all, first_purchase, selected.
	Eligibility string `json:"eligibility"`
	// Whether the assistant may offer it; otherwise the customer has to know
	// it.
	Public bool `json:"public"`
}

// DiscountCodeCreateAmount is the amount it takes off the order. Send this or
// `percent`.
type DiscountCodeCreateAmount struct {
	Amount int64 `json:"amount"`
	// Must be the workspace's currency.
	Currency string `json:"currency"`
}

// DiscountCodeCreateMaxDiscount is the most it takes off one order.
type DiscountCodeCreateMaxDiscount struct {
	Amount int64 `json:"amount"`
	// Must be the workspace's currency.
	Currency string `json:"currency"`
}

// DiscountCodeCreateMinSubtotal is what the order must add up to.
type DiscountCodeCreateMinSubtotal struct {
	Amount int64 `json:"amount"`
	// Must be the workspace's currency.
	Currency string `json:"currency"`
}

type DiscountCodeCreate struct {
	// Letters, digits, `-` and `_`. Stored in upper case; unique in the
	// workspace.
	Code        string  `json:"code"`
	Description *string `json:"description,omitempty"`
	// The share it takes off, from 0.01 to 100. Send this or `amount`.
	Percent *float64 `json:"percent,omitempty"`
	// The amount it takes off the order. Send this or `percent`.
	Amount *DiscountCodeCreateAmount `json:"amount,omitempty"`
	// The most it takes off one order.
	MaxDiscount *DiscountCodeCreateMaxDiscount `json:"max_discount,omitempty"`
	// What the order must add up to.
	MinSubtotal        *DiscountCodeCreateMinSubtotal `json:"min_subtotal,omitempty"`
	StartsAt           *string                        `json:"starts_at,omitempty"`
	EndsAt             *string                        `json:"ends_at,omitempty"`
	MaxUses            *int64                         `json:"max_uses,omitempty"`
	MaxUsesPerCustomer *int64                         `json:"max_uses_per_customer,omitempty"`
	// Only for customers who never bought. Left out, anyone.
	FirstPurchaseOnly *bool `json:"first_purchase_only,omitempty"`
	// Whether the assistant may offer it. Left out, it may; send `false` for a
	// code only whoever has it knows.
	Public *bool `json:"public,omitempty"`
	// The ways of paying it is good for. Left out, any. One of: online,
	// online_transfer, bank_transfer, cash.
	PaymentMethods *[]string `json:"payment_methods,omitempty"`
	// The products it discounts: each one's `id`, or `ext:` followed by your
	// `external_id`. Left out with `category_ids`, everything.
	ProductIDs  *[]string `json:"product_ids,omitempty"`
	CategoryIDs *[]string `json:"category_ids,omitempty"`
}

type DiscountCodeList struct {
	Object string         `json:"object"`
	Data   []DiscountCode `json:"data"`
	// Send it as `cursor` to read the next page. Null on the last page.
	NextCursor *string `json:"next_cursor"`
}

// PageData returns the items of the page.
func (p *DiscountCodeList) PageData() []DiscountCode { return p.Data }

// PageNextCursor returns the cursor of the next page; nil on the last.
func (p *DiscountCodeList) PageNextCursor() *string { return p.NextCursor }

type DiscountCodeValidateItemsItem struct {
	// The product's `id`, or `ext:` followed by your `external_id`.
	ProductID string `json:"product_id"`
	Quantity  int64  `json:"quantity"`
}

type DiscountCodeValidate struct {
	Code string `json:"code"`
	// Who would use it: the customer's `id`, or `ext:` followed by your
	// `external_id`.
	CustomerID string                          `json:"customer_id"`
	Items      []DiscountCodeValidateItemsItem `json:"items"`
	// How the customer would pay; some codes are good for some ways only. One
	// of: online, online_transfer, bank_transfer, cash.
	PaymentMethod *string `json:"payment_method,omitempty"`
}

// DiscountCodeValidation is whether a customer can use a discount code on some
// products.
type DiscountCodeValidation struct {
	Object string `json:"object"`
	Code   string `json:"code"`
	Valid  bool   `json:"valid"`
	// Why it cannot be used, when `valid` is false. `not_found`: no such code.
	// `inactive`: switched off. `not_started` and `expired`: outside its dates.
	// `minimum_not_reached`: the products add up to too little.
	// `payment_method`: not for that way of paying. `not_eligible`: not for
	// this customer. `limit_reached`: used up. `not_applicable`: none of the
	// products take it. One of: not_found, inactive, not_started, expired,
	// minimum_not_reached, payment_method, not_eligible, limit_reached,
	// not_applicable, gift_card_used.
	Reason *string `json:"reason"`
	// The reason as the customer is told, in the business's language.
	Message *string `json:"message"`
	// What the products add up to at their list prices.
	Subtotal Money `json:"subtotal"`
	// What the code would take off these products; 0 when it is not valid. An
	// order's promotions may save more, and then the code is set aside: `POST
	// /orders/quote` says what an order really pays.
	Discount Money `json:"discount"`
}

// Dispute is a chargeback: a customer contested a card payment with their bank.
// It is answered in the provider's own dashboard; the payment keeps its
// history.
type Dispute struct {
	ID         string `json:"id"`
	Object     string `json:"object"`
	PaymentID  string `json:"payment_id"`
	LocationID string `json:"location_id"`
	// `open` waits for the bank's decision; `won` gave the money back to the
	// business; `lost` kept it with the customer. One of: open, won, lost.
	Status string `json:"status"`
	// What the customer contested.
	Amount Money `json:"amount"`
	// Why, as the provider reports it.
	Reason *string `json:"reason"`
	// Until when the business can send its evidence, in the provider's own
	// dashboard. Null when the provider set no deadline.
	EvidenceDueAt *string `json:"evidence_due_at"`
	// When the provider reported the chargeback.
	OpenedAt   string  `json:"opened_at"`
	ResolvedAt *string `json:"resolved_at"`
	// A moment in UTC, in ISO 8601.
	UpdatedAt string `json:"updated_at"`
}

type DisputeList struct {
	Object string    `json:"object"`
	Data   []Dispute `json:"data"`
	// Send it as `cursor` to read the next page. Null on the last page.
	NextCursor *string `json:"next_cursor"`
}

// PageData returns the items of the page.
func (p *DisputeList) PageData() []Dispute { return p.Data }

// PageNextCursor returns the cursor of the next page; nil on the last.
func (p *DisputeList) PageNextCursor() *string { return p.NextCursor }

type EnrollmentClassSessionService struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// EnrollmentClassSession is the class the seat is in.
type EnrollmentClassSession struct {
	ID      string                        `json:"id"`
	Service EnrollmentClassSessionService `json:"service"`
	// A moment in UTC, in ISO 8601.
	StartsAt string `json:"starts_at"`
	// A moment in UTC, in ISO 8601.
	EndsAt string `json:"ends_at"`
}

type EnrollmentCustomer struct {
	ID         string  `json:"id"`
	ExternalID *string `json:"external_id"`
	Name       *string `json:"name"`
	Phone      *string `json:"phone"`
}

// Enrollment is a customer's seat in a class.
type Enrollment struct {
	ID     string `json:"id"`
	Object string `json:"object"`
	// The enrollment's number, as the business and the customer read it. Null
	// while the person only waits in line.
	Reference  *string `json:"reference"`
	LocationID string  `json:"location_id"`
	// `enrolled` has a seat; `waitlisted` is in line for one; `canceled` gave
	// it up. One of: enrolled, waitlisted, canceled.
	Status string `json:"status"`
	// The class the seat is in.
	ClassSession EnrollmentClassSession `json:"class_session"`
	Customer     EnrollmentCustomer     `json:"customer"`
	// How many seats the customer took.
	Seats int64 `json:"seats"`
	// Whether it is the customer's trial class.
	Trial bool `json:"trial"`
	// Whether the team marked that the customer did not come. The same as
	// `attendance: no_show`.
	NoShow bool `json:"no_show"`
	// Whether the customer came. `no_show`: the team marked them absent.
	// `attended`: the class started and nobody marked them absent. Wonkka keeps
	// only who was absent from a class, so `attended` is what every started
	// class reads until someone is marked `no_show`: it does not mean anyone
	// checked them in. Null while the class has not started, and for a place
	// that is waiting or cancelled. One of: attended, no_show.
	Attendance *string `json:"attendance"`
	// Since when they wait in line, which is their place in it. Null for a seat
	// taken right away.
	WaitlistedAt *string `json:"waitlisted_at"`
	// Until when the seat that freed up is kept for them, while they are
	// `waitlisted` and were offered it. Null when no offer is open.
	OfferExpiresAt *string `json:"offer_expires_at"`
	// Why the team cancelled it, in their words. Null when it is not cancelled,
	// and when the customer gave it up or it ended by itself.
	CancellationReason *string `json:"cancellation_reason"`
	// The membership that pays for the seat, when the customer's plan covers
	// it.
	MembershipID *string `json:"membership_id"`
	Total        Money   `json:"total"`
	// What the business collected and still keeps, online or by hand:
	// everything collected less `refunded`.
	Paid Money `json:"paid"`
	// What was given back to the customer, of what they had paid.
	Refunded Money `json:"refunded"`
	// What is still owed: `total` less everything collected, which is `paid`
	// plus `refunded`, and never below 0. A refund does not reopen the debt:
	// paid in full and then refunded in full, it reads `paid` 0, `refunded` the
	// total and `balance` 0.
	Balance Money `json:"balance"`
	// A moment in UTC, in ISO 8601.
	CreatedAt string `json:"created_at"`
	// A moment in UTC, in ISO 8601.
	UpdatedAt  string  `json:"updated_at"`
	CanceledAt *string `json:"canceled_at"`
}

type EnrollmentAttendance struct {
	// `no_show`: they did not come, which gives the seat back. `attended` and
	// `clear` do the same thing: both take that mark off. Wonkka keeps only who
	// was absent from a class, so there is no separate "came" mark to set or to
	// clear, and the enrollment's `attendance` reads `attended` afterwards. One
	// of: attended, no_show, clear.
	Attendance string `json:"attendance"`
}

type EnrollmentCancel struct {
	// Why it is cancelled. The customer reads it.
	Reason string `json:"reason"`
	// Whether the customer is told on WhatsApp. Left out, they are.
	NotifyCustomer *bool `json:"notify_customer,omitempty"`
	// For a member's class from their fixed days: `true` leaves it to make up
	// another day, `false` does not. Left out, the plan's rules decide.
	Makeup *bool `json:"makeup,omitempty"`
}

type EnrollmentCreate struct {
	// Who takes the seat: the customer's `id`, or `ext:` followed by your
	// `external_id`. Create the customer first with `PUT /customers/{id}`.
	CustomerID string `json:"customer_id"`
	// The class, from `GET /classes`.
	ClassSessionID string `json:"class_session_id"`
	// `single` is one class at the class's price that day. `trial` is the
	// customer's trial class, at the trial price, where the class offers one
	// and they have not taken theirs. `makeup` seats a member in place of a
	// class of their fixed schedule they skipped
	// (`makeup_of_class_session_id`), covered by their plan. `membership` seats
	// a member with their plan in a class outside their fixed schedule: it
	// takes one use of the benefit that covers the class, of that class's week
	// or of the period, and charges nothing. Left out, `single`. One of:
	// single, trial, makeup, membership.
	Kind *string `json:"kind,omitempty"`
	// With `kind: makeup`, the class the member skipped and makes up here: a
	// `class_session_id` of their membership's `makeups`.
	MakeupOfClassSessionID *string `json:"makeup_of_class_session_id,omitempty"`
	// With `kind: membership`, the membership whose plan pays for the seat.
	// Left out, the customer's membership that covers the class.
	MembershipID *string `json:"membership_id,omitempty"`
	// What to do when the class is full: `true` puts the customer in line
	// (`status: waitlisted`), and Wonkka offers them the seat on WhatsApp when
	// one frees up. Left out, a full class answers `enrollment.rejected`. With
	// `kind: membership` the plan has to cover the class now, and its use is
	// taken, checked again, when they take the seat they are offered. A trial
	// class and a make-up never wait in line.
	Waitlist *bool `json:"waitlist,omitempty"`
}

type EnrollmentList struct {
	Object string       `json:"object"`
	Data   []Enrollment `json:"data"`
	// Send it as `cursor` to read the next page. Null on the last page.
	NextCursor *string `json:"next_cursor"`
}

// PageData returns the items of the page.
func (p *EnrollmentList) PageData() []Enrollment { return p.Data }

// PageNextCursor returns the cursor of the next page; nil on the last.
func (p *EnrollmentList) PageNextCursor() *string { return p.NextCursor }

type EnrollmentMove struct {
	// The class they come to instead: another session of the same class, from
	// `GET /classes`.
	ClassSessionID string `json:"class_session_id"`
}

// EnrollmentPaymentAmount is what was collected. Left out, it is everything the
// enrollment still owes.
type EnrollmentPaymentAmount struct {
	Amount   int64  `json:"amount"`
	Currency string `json:"currency"`
}

type EnrollmentPayment struct {
	// How the customer paid. One of: cash, bank_transfer, card, other.
	Method string `json:"method"`
	// What was collected. Left out, it is everything the enrollment still owes.
	Amount *EnrollmentPaymentAmount `json:"amount,omitempty"`
	// Your id for the payment. Sending the same one again records nothing new,
	// so a retry is safe.
	ExternalID *string `json:"external_id,omitempty"`
	Note       *string `json:"note,omitempty"`
	// Whether the customer gets the receipt on WhatsApp. Left out, the
	// business's own rule decides.
	NotifyCustomer *bool `json:"notify_customer,omitempty"`
}

// Event is something that changed in the workspace.
type Event struct {
	ID     string `json:"id"`
	Object string `json:"object"`
	// One of: order.created, order.updated, order.overdue,
	// order_intake.updated, product.created, product.updated, product.deleted,
	// product.stock_changed, table_bill.opened, table_bill.updated,
	// table_bill.closed, table_reservation.created, table_reservation.updated,
	// booking.created, booking.updated, class_session.created,
	// class_session.updated, enrollment.created, enrollment.updated,
	// enrollment.waitlist_offered, membership.created, membership.updated,
	// membership.payment_due, membership.payment_paid, membership.expired,
	// membership.plan_change_requested, membership.renewal_requested,
	// check_in.created, work_order.created, work_order.updated, asset.created,
	// asset.updated, service.created, service.updated, professional.created,
	// professional.updated, block.created, block.deleted, customer.created,
	// customer.updated, record.completed, conversation.handoff_requested,
	// conversation.resolved, message.received, survey.responded,
	// payment.created, payment.paid, payment.failed, payment.expired,
	// payment.canceled, payment.refunded, payment.review_required,
	// payment.disputed, invoice.issued, credit_note.issued.
	Type string `json:"type"`
	// A moment in UTC, in ISO 8601.
	CreatedAt string `json:"created_at"`
	// What the event is about as it is now, told apart by its `object`: an
	// order, a location's order settings, a product, a booking, a service, a
	// professional, a block, a class session, an enrollment, a membership, a
	// check-in, a customer, a customer record, a conversation, a message, a
	// survey response, a payment, an invoice, a work order, an asset, a table
	// bill or a table reservation (a credit note is an invoice with `kind:
	// credit_note`). Null when it no longer exists, except a removed block,
	// which is sent as it was, and a deleted product, which is sent as its `id`
	// with `deleted: true`.
	Data json.RawMessage `json:"data"`
}

type EventList struct {
	Object string  `json:"object"`
	Data   []Event `json:"data"`
	// Send it as `cursor` to read the next page. Null on the last page.
	NextCursor *string `json:"next_cursor"`
}

// PageData returns the items of the page.
func (p *EventList) PageData() []Event { return p.Data }

// PageNextCursor returns the cursor of the next page; nil on the last.
func (p *EventList) PageNextCursor() *string { return p.NextCursor }

type GiftCardBuyer struct {
	ID         string  `json:"id"`
	ExternalID *string `json:"external_id"`
	Name       *string `json:"name"`
	Phone      *string `json:"phone"`
}

type GiftCard struct {
	ID         string `json:"id"`
	Object     string `json:"object"`
	LocationID string `json:"location_id"`
	// What the holder types or shows when paying: send it as `discount_code`
	// when quoting or creating an order, a booking or an enrollment. It pays up
	// to its balance on top of the promotions, and what it does not use stays
	// on it.
	Code string `json:"code"`
	// `pending` waits for its payment and works once it is paid; `used` has no
	// balance left; `expired` passed `expires_at`; `canceled` was taken back by
	// the business. One of: pending, active, used, expired, canceled.
	State string `json:"state"`
	// What it was sold for.
	Value Money `json:"value"`
	// What is left to spend.
	Balance       Money   `json:"balance"`
	RecipientName *string `json:"recipient_name"`
	Message       *string `json:"message"`
	// Who bought it. Null when that customer was deleted.
	Buyer *GiftCardBuyer `json:"buyer"`
	// The sale, as payments name it.
	OperationReference *string `json:"operation_reference"`
	// The card's page: its value, balance, code and QR, for whoever holds it.
	URL         string  `json:"url"`
	ExpiresAt   *string `json:"expires_at"`
	ActivatedAt *string `json:"activated_at"`
	// A moment in UTC, in ISO 8601.
	CreatedAt string `json:"created_at"`
}

type GiftCardCreate struct {
	// Who buys it, who pays and who gets it on WhatsApp once paid: the
	// customer's `id`, or `ext:` followed by your `external_id`.
	CustomerID string `json:"customer_id"`
	// What it is worth, in the currency's minor unit.
	Amount        int64   `json:"amount"`
	RecipientName *string `json:"recipient_name,omitempty"`
	// Shown on the card's page.
	Message *string `json:"message,omitempty"`
	// Months it lasts, counted from its payment. Left out, it never expires.
	ValidityMonths *int64 `json:"validity_months,omitempty"`
	// How it is paid. A way your system already collected (`cash`,
	// `bank_transfer`, `card`, `other`) is written down as paid and the card
	// works at once; with `online` or `online_transfer` Wonkka sends the
	// customer the link and the card works once it is paid. One of: cash,
	// bank_transfer, card, other, online, online_transfer.
	PaymentMethod string `json:"payment_method"`
}

type GiftCardList struct {
	Object string     `json:"object"`
	Data   []GiftCard `json:"data"`
	// Send it as `cursor` to read the next page. Null on the last page.
	NextCursor *string `json:"next_cursor"`
}

// PageData returns the items of the page.
func (p *GiftCardList) PageData() []GiftCard { return p.Data }

// PageNextCursor returns the cursor of the next page; nil on the last.
func (p *GiftCardList) PageNextCursor() *string { return p.NextCursor }

type HoursChangeProfessional struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type HoursChangeHoursItem struct {
	// The day of the week, from 0 (Sunday) to 6 (Saturday).
	DayOfWeek int64 `json:"day_of_week"`
	// When it opens, as `HH:MM` in the location's time zone.
	StartTime string `json:"start_time"`
	// When it closes, as `HH:MM` in the location's time zone.
	EndTime string `json:"end_time"`
}

// HoursChange is a week of hours the location, or one professional, keeps from
// one date until another, or for good, in place of the usual week (summer
// hours). On a date two of the same owner cover, the one that starts last
// holds. On the dates of one of the location's, professionals and units work
// only what it leaves open of their own hours.
type HoursChange struct {
	ID         string `json:"id"`
	Object     string `json:"object"`
	LocationID string `json:"location_id"`
	// Whose hours it changes: the location's or one professional's. One of:
	// location, professional.
	Scope        string                   `json:"scope"`
	Professional *HoursChangeProfessional `json:"professional"`
	// The first day it holds, as `YYYY-MM-DD` in the location's time zone.
	StartsOn string  `json:"starts_on"`
	EndsOn   *string `json:"ends_on"`
	Name     *string `json:"name"`
	// The week it keeps on those days, in place of the usual one. A day of the
	// week with no stretch is closed.
	Hours []HoursChangeHoursItem `json:"hours"`
	// A moment in UTC, in ISO 8601.
	CreatedAt string `json:"created_at"`
	// A moment in UTC, in ISO 8601.
	UpdatedAt string `json:"updated_at"`
}

type HoursChangeCreateHoursItem struct {
	// The day of the week, from 0 (Sunday) to 6 (Saturday).
	DayOfWeek int64 `json:"day_of_week"`
	// When it opens, as `HH:MM` in the location's time zone.
	StartTime string `json:"start_time"`
	// When it closes, as `HH:MM` in the location's time zone.
	EndTime string `json:"end_time"`
}

type HoursChangeCreate struct {
	// This professional's hours, kept inside the location's usual week. Left
	// out, the location's.
	ProfessionalID *string `json:"professional_id,omitempty"`
	// The first day it holds, as `YYYY-MM-DD`: today or later, in the
	// location's time zone.
	StartsOn string           `json:"starts_on"`
	EndsOn   Nullable[string] `json:"ends_on,omitempty"`
	// A name for the team.
	Name *string `json:"name,omitempty"`
	// The week it keeps on those days: at least one stretch, none overlapping
	// another of its day. A day left out is closed.
	Hours []HoursChangeCreateHoursItem `json:"hours"`
}

type HoursChangeDeleted struct {
	ID      string `json:"id"`
	Object  string `json:"object"`
	Deleted bool   `json:"deleted"`
}

type HoursChangeList struct {
	Object string        `json:"object"`
	Data   []HoursChange `json:"data"`
	// Send it as `cursor` to read the next page. Null on the last page.
	NextCursor *string `json:"next_cursor"`
}

// PageData returns the items of the page.
func (p *HoursChangeList) PageData() []HoursChange { return p.Data }

// PageNextCursor returns the cursor of the next page; nil on the last.
func (p *HoursChangeList) PageNextCursor() *string { return p.NextCursor }

// Invoice is an electronic invoice or credit note the business issued for a
// payment.
type Invoice struct {
	ID         string `json:"id"`
	Object     string `json:"object"`
	LocationID string `json:"location_id"`
	// An `invoice` for a payment, or a `credit_note` that takes back an invoice
	// or part of it. One of: invoice, credit_note.
	Kind string `json:"kind"`
	// The voucher's letter, as the tax agency classes it.
	Letter *string `json:"letter"`
	// The sales point and the number, as the voucher prints.
	Number *string `json:"number"`
	// The authorization code the tax agency gave it.
	Cae *string `json:"cae"`
	// The day the authorization code expires.
	CaeExpiresOn *string `json:"cae_expires_on"`
	// The day the voucher is dated.
	IssuedOn *string `json:"issued_on"`
	Amount   Money   `json:"amount"`
	// The payment it invoices.
	PaymentID  *string `json:"payment_id"`
	CustomerID *string `json:"customer_id"`
	// For a credit note, the invoice it takes back.
	CreditsInvoiceID *string `json:"credits_invoice_id"`
	// Whether it was issued in the tax agency's test environment, with no
	// fiscal value.
	Test bool `json:"test"`
	// The voucher's public page, as the customer opens it.
	URL string `json:"url"`
	// The voucher as a PDF. Anyone with the link can open it.
	PdfURL string `json:"pdf_url"`
	// When the tax agency authorized it.
	IssuedAt string `json:"issued_at"`
}

type InvoiceList struct {
	Object string    `json:"object"`
	Data   []Invoice `json:"data"`
	// Send it as `cursor` to read the next page. Null on the last page.
	NextCursor *string `json:"next_cursor"`
}

// PageData returns the items of the page.
func (p *InvoiceList) PageData() []Invoice { return p.Data }

// PageNextCursor returns the cursor of the next page; nil on the last.
func (p *InvoiceList) PageNextCursor() *string { return p.NextCursor }

type LiveChargePays struct {
	// One of: order, booking, enrollment, membership, work_order,
	// table_reservation.
	Type string `json:"type"`
	ID   string `json:"id"`
}

type LiveChargeInstrument struct {
	// `qr`: show `qr_payload` as a QR; `link`: a page to open, or to show as a
	// QR; `cvu`: the business's CVU at Cresium. One of: qr, link, cvu.
	Kind string `json:"kind"`
	// What the QR encodes, for `qr`.
	QrPayload *string `json:"qr_payload"`
	// The page, for `link`.
	URL *string `json:"url"`
	// The CVU, for `cvu`.
	Account *string `json:"account"`
	// The CVU's alias.
	Alias *string `json:"alias"`
	// Who the account belongs to: the business.
	Holder *string `json:"holder"`
}

// LiveCharge is money the team asks for in front of the buyer, which a provider
// collects while they wait: a QR, a CVU or a card link.
type LiveCharge struct {
	// The charge's payment: the same `id` reads it in `GET /payments/{id}`.
	ID         string `json:"id"`
	Object     string `json:"object"`
	LocationID string `json:"location_id"`
	// `waiting` for the buyer to pay; `confirming`: the provider took the money
	// and is confirming it; `paid`; `failed`, `expired` and `canceled`
	// collected nothing; `review` waits for the team (a second payment, an
	// answer that was lost). One of: waiting, confirming, paid, failed,
	// expired, canceled, review.
	Status string `json:"status"`
	// One of: qr, cvu, card.
	Way    string `json:"way"`
	Amount Money  `json:"amount"`
	// What it charges for.
	Pays *LiveChargePays `json:"pays"`
	// When the provider stops offering it. Null where it has no window.
	ExpiresAt *string `json:"expires_at"`
	// What the buyer pays with. Only the answer that starts the charge carries
	// it (and its replay with the same `Idempotency-Key`): keep it to show it.
	// Null when reading the charge again.
	Instrument *LiveChargeInstrument `json:"instrument"`
}

// LiveChargeCreateAmount is what to charge now, when it is a part of what is
// owed. Left out, everything it still owes.
type LiveChargeCreateAmount struct {
	Amount   int64  `json:"amount"`
	Currency string `json:"currency"`
}

type LiveChargeCreate struct {
	// The order: its `id`, or `ext:` followed by your `external_id` to ask
	// payment for.
	OrderID *string `json:"order_id,omitempty"`
	// The booking: its `id`, or `ext:` followed by your `external_id` to ask
	// payment for.
	BookingID *string `json:"booking_id,omitempty"`
	// The enrollment, by its `id` to ask payment for.
	EnrollmentID *string `json:"enrollment_id,omitempty"`
	// The work order, by its `id` to ask payment for.
	WorkOrderID *string `json:"work_order_id,omitempty"`
	// The membership whose waiting fee to charge, by its `id`.
	MembershipID *string `json:"membership_id,omitempty"`
	// How the buyer pays: `qr`, a Mercado Pago QR for the exact amount, which
	// any wallet scans; `cvu`, a transfer to the business's CVU at Cresium;
	// `card`, a Mercado Pago checkout the buyer opens. Only the ways the
	// location has connected are taken. One of: qr, cvu, card.
	Way string `json:"way"`
	// What to charge now, when it is a part of what is owed. Left out,
	// everything it still owes.
	Amount *LiveChargeCreateAmount `json:"amount,omitempty"`
}

type LocationCoordinates struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

// Location is a place the business sells or works from.
type Location struct {
	ID      string  `json:"id"`
	Object  string  `json:"object"`
	Name    string  `json:"name"`
	Address *string `json:"address"`
	// IANA time zone of the location.
	Timezone string `json:"timezone"`
	// Where the location is on the map. Null when the business did not pick its
	// address from the map.
	Coordinates *LocationCoordinates `json:"coordinates"`
	// The ways a customer can pay ahead here, as a write takes them in
	// `payment_method`. `online` is a Mercado Pago checkout, `online_transfer`
	// a bank transfer Wonkka confirms by itself, `bank_transfer` a transfer the
	// team confirms, and `cash` an order paid when it is picked up or
	// delivered. Empty when nothing is paid ahead. One of: online,
	// online_transfer, bank_transfer, cash.
	PaymentMethods []string `json:"payment_methods"`
	// How long a customer has to pay ahead for a booking, a class or an order
	// before what was held for them is freed. Null when the location does not
	// collect payments.
	PaymentWindowMinutes *int64 `json:"payment_window_minutes"`
	// What the location has switched on that the owner's plan includes. An
	// endpoint of a module that is off here answers with its `*.not_enabled`
	// error. One of: reservations, rentals, classes, memberships, access,
	// commerce, counter, dining, work_orders, records, payments, staff,
	// resources, analytics, advanced_catalog, satisfaction_surveys,
	// automatic_printing, electronic_invoicing.
	Modules []string `json:"modules"`
	// A moment in UTC, in ISO 8601.
	CreatedAt string `json:"created_at"`
}

type LocationList struct {
	Object string     `json:"object"`
	Data   []Location `json:"data"`
	// Send it as `cursor` to read the next page. Null on the last page.
	NextCursor *string `json:"next_cursor"`
}

// PageData returns the items of the page.
func (p *LocationList) PageData() []Location { return p.Data }

// PageNextCursor returns the cursor of the next page; nil on the last.
func (p *LocationList) PageNextCursor() *string { return p.NextCursor }

// LoyaltyProgramReward is what a full card gives, as a personal code.
type LoyaltyProgramReward struct {
	// `free_item` gives `units` of what it covers free; `percentage` and
	// `fixed` take a share or an amount off. One of: free_item, percentage,
	// fixed.
	Type    string   `json:"type"`
	Units   *int64   `json:"units"`
	Percent *float64 `json:"percent"`
	Amount  *Money   `json:"amount"`
}

type LoyaltyProgram struct {
	ID         string `json:"id"`
	Object     string `json:"object"`
	LocationID string `json:"location_id"`
	Name       string `json:"name"`
	// `paused` keeps the rewards already earned but counts no new visits.
	// Archived cards are not listed. One of: active, paused.
	Status string `json:"status"`
	// Visits that fill the card and earn its reward.
	StampsRequired int64 `json:"stamps_required"`
	// What a full card gives, as a personal code.
	Reward              LoyaltyProgramReward `json:"reward"`
	CustomersWithStamps int64                `json:"customers_with_stamps"`
	// Rewards earned and not used yet.
	RewardsAvailable int64 `json:"rewards_available"`
	RewardsRedeemed  int64 `json:"rewards_redeemed"`
}

type LoyaltyProgramList struct {
	Object string           `json:"object"`
	Data   []LoyaltyProgram `json:"data"`
	// Send it as `cursor` to read the next page. Null on the last page.
	NextCursor *string `json:"next_cursor"`
}

// PageData returns the items of the page.
func (p *LoyaltyProgramList) PageData() []LoyaltyProgram { return p.Data }

// PageNextCursor returns the cursor of the next page; nil on the last.
func (p *LoyaltyProgramList) PageNextCursor() *string { return p.NextCursor }

type MembershipCustomer struct {
	ID         string  `json:"id"`
	ExternalID *string `json:"external_id"`
	Name       *string `json:"name"`
	Phone      *string `json:"phone"`
}

type MembershipPlan struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// MembershipInterval is how often the plan is paid: every `count` `unit`s.
type MembershipInterval struct {
	// One of: day, week, month, year.
	Unit  string `json:"unit"`
	Count int64  `json:"count"`
}

type MembershipAutomaticDebit struct {
	// `active`: Mercado Pago charges every period by itself. `retrying`: the
	// period's charge was refused and Mercado Pago tries again. `failed`: it
	// ran out of tries, so that period went out as a payment link; the next one
	// is charged as usual. One of: active, retrying, failed.
	Status string `json:"status"`
	// When Mercado Pago charges next.
	NextChargeAt *string `json:"next_charge_at"`
}

type MembershipFixedSlotsItemService struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type MembershipFixedSlotsItem struct {
	// The weekly schedule, from `GET /class-schedules`.
	ScheduleID string `json:"schedule_id"`
	// From 0 (Sunday) to 6 (Saturday).
	Weekday   int64                           `json:"weekday"`
	StartTime string                          `json:"start_time"`
	Service   MembershipFixedSlotsItemService `json:"service"`
}

type MembershipMakeupsItemService struct {
	Name string `json:"name"`
}

type MembershipMakeupsItem struct {
	// The class they missed: one they skipped, or one the business closed or
	// cancelled. Send it as `makeup_of_class_session_id` when enrolling them in
	// another.
	ClassSessionID string                       `json:"class_session_id"`
	Service        MembershipMakeupsItemService `json:"service"`
	// A moment in UTC, in ISO 8601.
	StartsAt string `json:"starts_at"`
	// They have to take another class before then.
	MakeupUntil string `json:"makeup_until"`
}

type MembershipBenefitsItem struct {
	Name string `json:"name"`
	// One of: service, access.
	Kind      string  `json:"kind"`
	ServiceID *string `json:"service_id"`
	// Uses given for the stretch. Null is unlimited.
	Granted *int64 `json:"granted"`
	Used    int64  `json:"used"`
	// A moment in UTC, in ISO 8601.
	StartsAt string `json:"starts_at"`
	// A moment in UTC, in ISO 8601.
	EndsAt string `json:"ends_at"`
}

// Membership is a customer's membership: the plan they pay and how it stands.
type Membership struct {
	ID         string `json:"id"`
	Object     string `json:"object"`
	LocationID string `json:"location_id"`
	// `active` has its fee paid or, once `current_period_end` passed, is still
	// inside the plan's days to pay (`standing` reads `owing`); `past_due` owes
	// a fee: its days to pay ran out, or the member joined with a first fee
	// still to pay online; `paused` is on hold; `canceled` and `expired` ended.
	// Only an `active` membership whose paid period has not ended opens the
	// door: the days to pay are for paying, and let nobody in. One of: active,
	// past_due, paused, canceled, expired.
	Status   string             `json:"status"`
	Customer MembershipCustomer `json:"customer"`
	// The plan the member is on. Null when it was deleted.
	Plan *MembershipPlan `json:"plan"`
	// `pack` is a pack bought once: it never renews, is not paused and ends
	// when it expires or its benefits run out. A customer may hold several. One
	// of: recurring, pack.
	Type string `json:"type"`
	// What the member pays each period.
	Price Money `json:"price"`
	// How often the plan is paid: every `count` `unit`s.
	Interval MembershipInterval `json:"interval"`
	// A moment in UTC, in ISO 8601.
	CurrentPeriodStart string `json:"current_period_start"`
	// Until when what was paid lasts.
	CurrentPeriodEnd string `json:"current_period_end"`
	// Where the member stands with their fee, as the panel shows it. `current`:
	// paid, more than a week left. `expiring`: paid, ends within a week.
	// `owing`: the period ended and its fee can still be paid on time.
	// `expired`: past the days to pay. `pending`: joined with a first fee still
	// to pay online. `inactive`: paused or ended. One of: current, expiring,
	// owing, expired, pending, inactive.
	Standing string `json:"standing"`
	// The end of the last day the next fee can be paid on time:
	// `current_period_end` plus the plan's days to pay.
	PayUntil string `json:"pay_until"`
	// The fee the member owes right now, without the late fee: a fee waiting to
	// be paid, or the period after the one that ended. Zero when nothing is
	// owed.
	AmountDue Money `json:"amount_due"`
	// What paying `amount_due` today adds for being late, by the plan's
	// `late_fees`. Zero when it is on time.
	LateFee Money `json:"late_fee"`
	// Where the customer pays the fee online, while a payment link is open.
	// Null otherwise.
	PaymentURL *string `json:"payment_url"`
	// The day of the month the plan is paid on. Null when the member pays on
	// the day they joined.
	BillingDay *int64 `json:"billing_day"`
	// The member's latest check-in at the location. Null when they never came
	// in.
	LastVisitAt *string `json:"last_visit_at"`
	// The member's automatic debit, when the business's Mercado Pago charges
	// them every period. Null when they pay each fee from a reminder or by
	// hand. A fee registered another way (`POST /memberships/{id}/renew`, or
	// the team at the desk) ends the automatic debit too.
	AutomaticDebit *MembershipAutomaticDebit `json:"automatic_debit"`
	// The class days and times the member keeps every week. Each paid period
	// seats them in those classes, covered by the plan.
	FixedSlots []MembershipFixedSlotsItem `json:"fixed_slots"`
	// Classes of their fixed schedule the member missed and can still make up:
	// the ones they skipped, and the ones the business closed or cancelled.
	Makeups []MembershipMakeupsItem `json:"makeups"`
	// What the plan gives the member right now and how much of it was used: one
	// entry per benefit, for the period or the week that is running.
	Benefits []MembershipBenefitsItem `json:"benefits"`
	// Since when it is on hold. While the status is still `active`, a pause
	// booked for that moment: the end of the paid period, on a plan that pauses
	// that way. Null when there is no pause.
	PausedAt *string `json:"paused_at"`
	// Why it was paused, in the words of whoever paused it. Null when none was
	// given, and when there is no pause.
	PauseReason *string `json:"pause_reason"`
	// The day the member plans to be back, as `YYYY-MM-DD` in the location's
	// time zone: Wonkka resumes the membership that day. When that day finds no
	// paid time left to come back to, the membership stays paused and this goes
	// back to null: renew it instead. Null when the pause has no end set.
	ResumesOn  *string `json:"resumes_on"`
	CanceledAt *string `json:"canceled_at"`
	// A moment in UTC, in ISO 8601.
	CreatedAt string `json:"created_at"`
	// A moment in UTC, in ISO 8601.
	UpdatedAt string `json:"updated_at"`
}

type MembershipBenefitAdjust struct {
	// Which benefit of the plan: one that covers a `service`, or its visits
	// (`access`). One of: service, access.
	Kind string `json:"kind"`
	// With `service`, the service the benefit covers.
	ServiceID *string `json:"service_id,omitempty"`
	// How many uses the member had in the week or period that is running, what
	// Wonkka booked included. It cannot go under what Wonkka booked nor over
	// what the plan gives.
	Used int64 `json:"used"`
}

type MembershipCancel struct {
	// Why it ends. Kept with the cancellation; the team reads it.
	Reason *string `json:"reason,omitempty"`
}

type MembershipCouponDiscount struct {
	// One of: percentage, fixed_amount.
	Kind string `json:"kind"`
	// For `percentage`.
	Percentage *float64 `json:"percentage"`
	// For `fixed_amount`, in the business's currency. Null when it has no
	// amount in it.
	AmountOff *Money `json:"amount_off"`
}

// MembershipCoupon is a coupon the business created for its members' renewal
// fees. Not an order's discount code.
type MembershipCoupon struct {
	ID          string                   `json:"id"`
	Object      string                   `json:"object"`
	Code        string                   `json:"code"`
	Name        string                   `json:"name"`
	Description *string                  `json:"description"`
	Discount    MembershipCouponDiscount `json:"discount"`
	// How many charges it discounts. Null for every one.
	Cycles *int64 `json:"cycles"`
	// The last day it can be used, as `YYYY-MM-DD`.
	ExpiresOn *string `json:"expires_on"`
	MaxUses   *int64  `json:"max_uses"`
	Uses      int64   `json:"uses"`
	// One of: active, expired, used_up, archived.
	Status    string  `json:"status"`
	CreatedAt *string `json:"created_at"`
}

type MembershipCouponList struct {
	Object string             `json:"object"`
	Data   []MembershipCoupon `json:"data"`
	// Send it as `cursor` to read the next page. Null on the last page.
	NextCursor *string `json:"next_cursor"`
}

// PageData returns the items of the page.
func (p *MembershipCouponList) PageData() []MembershipCoupon { return p.Data }

// PageNextCursor returns the cursor of the next page; nil on the last.
func (p *MembershipCouponList) PageNextCursor() *string { return p.NextCursor }

type MembershipCouponPreviewDiscount struct {
	// One of: percentage, fixed_amount.
	Kind string `json:"kind"`
	// For `percentage`.
	Percentage *float64 `json:"percentage"`
	// For `fixed_amount`, in the business's currency. Null when it has no
	// amount in it.
	AmountOff *Money `json:"amount_off"`
}

// MembershipCouponPreview is what a coupon would do to a member's coming
// charges.
type MembershipCouponPreview struct {
	Object   string                          `json:"object"`
	Code     string                          `json:"code"`
	Name     string                          `json:"name"`
	Discount MembershipCouponPreviewDiscount `json:"discount"`
	Cycles   *int64                          `json:"cycles"`
	// Each charge before the coupon.
	Fee Money `json:"fee"`
	// Each charge with it.
	DiscountedFee Money `json:"discounted_fee"`
	// The first charge it would discount.
	StartsAt *string `json:"starts_at"`
	// The last one. Null when it lasts forever.
	EndsAt *string `json:"ends_at"`
}

type MembershipCouponPreviewRequest struct {
	// The coupon's code, as the business created it in Cobros. Case and spaces
	// do not matter.
	Code string `json:"code"`
}

type MembershipCouponSet struct {
	// The coupon's code, as the business created it in Cobros. Null takes the
	// coupon off.
	Code *string `json:"code"`
}

type MembershipCouponStateCoupon struct {
	Code string `json:"code"`
	// One of: percentage, fixed_amount.
	Kind string `json:"kind"`
	// For `percentage`.
	Percentage *float64 `json:"percentage"`
	// For `fixed_amount`, in the business's currency. Null when it has no
	// amount in it.
	AmountOff       *Money `json:"amount_off"`
	CyclesTotal     *int64 `json:"cycles_total"`
	CyclesRemaining *int64 `json:"cycles_remaining"`
}

// MembershipCouponState is the coupon on a membership.
type MembershipCouponState struct {
	Object       string `json:"object"`
	MembershipID string `json:"membership_id"`
	// Whether the membership can take a coupon: one that ended cannot.
	Available bool `json:"available"`
	// The fee before the coupon.
	Fee *Money `json:"fee"`
	// When the next fee is due: the first a new coupon discounts.
	NextChargeAt *string `json:"next_charge_at"`
	// The last fee the coupon discounts. Null while it lasts forever, and
	// without a coupon.
	EndsAt *string `json:"ends_at"`
	// The coupon on it. Null when it has none.
	Coupon *MembershipCouponStateCoupon `json:"coupon"`
}

type MembershipCreateScheduleItem struct {
	// The weekly schedule, from `GET /class-schedules`.
	ScheduleID string `json:"schedule_id"`
	// One of the schedule's days, from 0 (Sunday) to 6 (Saturday).
	Weekday int64 `json:"weekday"`
}

type MembershipCreate struct {
	// Who becomes a member: the customer's `id`, or `ext:` followed by your
	// `external_id`. Create the customer first with `PUT /customers/{id}`.
	CustomerID string `json:"customer_id"`
	// The plan, from `GET /membership-plans`.
	PlanID string `json:"plan_id"`
	// How the first period is paid. `cash`, `bank_transfer`, `card` and
	// `other`: your system already collected it, and Wonkka writes the payment
	// down and starts the membership as `active`. `online`: Wonkka sends the
	// customer a payment link on WhatsApp, and the membership is `past_due`
	// until they pay. `online_transfer` does the same with a transfer to the
	// business's account at Cresium, which Wonkka confirms by itself. Where the
	// location collects online with Mercado Pago and the plan renews by months
	// or years, paying that first fee also starts the automatic debit: Mercado
	// Pago charges each following period by itself. One of: cash,
	// bank_transfer, card, other, online, online_transfer.
	PaymentMethod string `json:"payment_method"`
	// The first day of the period paid, as `YYYY-MM-DD` in the location's time
	// zone. Left out, today. The period lasts one interval of the plan, or runs
	// to the plan's billing day when it has one.
	StartsOn *string `json:"starts_on,omitempty"`
	// The customer's document number, for a plan that asks for one
	// (`requires_document`). Saved to the customer only when their profile has
	// none.
	Document *string `json:"document,omitempty"`
	// For a member who already pays the business, brought over from another
	// system: the last day they paid for, as `YYYY-MM-DD` in the location's
	// time zone. The membership starts `active` through that day, no payment is
	// written down and the customer gets no message; renewals run from there.
	// Not with `payment_method: online` or `online_transfer`, and `starts_on`
	// is not read.
	CurrentPeriodEnd *string `json:"current_period_end,omitempty"`
	// The class days and times the member keeps, saved with the fee so they are
	// seated at once. A time that filled up meanwhile leaves the schedule
	// unsaved and the membership in: read `fixed_slots` and set it again with
	// `PUT /memberships/{id}/schedule`.
	Schedule *[]MembershipCreateScheduleItem `json:"schedule,omitempty"`
}

type MembershipList struct {
	Object string       `json:"object"`
	Data   []Membership `json:"data"`
	// Send it as `cursor` to read the next page. Null on the last page.
	NextCursor *string `json:"next_cursor"`
}

// PageData returns the items of the page.
func (p *MembershipList) PageData() []Membership { return p.Data }

// PageNextCursor returns the cursor of the next page; nil on the last.
func (p *MembershipList) PageNextCursor() *string { return p.NextCursor }

type MembershipPause struct {
	// Why it is paused. Kept with the pause; the team reads it.
	Reason *string `json:"reason,omitempty"`
	// The day the member plans to be back, as `YYYY-MM-DD` in the location's
	// time zone, after today. Wonkka resumes the membership that day. Left out,
	// it stays paused until it is resumed.
	ResumesOn *string `json:"resumes_on,omitempty"`
}

type MembershipPlanList struct {
	Object string           `json:"object"`
	Data   []MembershipPlan `json:"data"`
	// Send it as `cursor` to read the next page. Null on the last page.
	NextCursor *string `json:"next_cursor"`
}

// PageData returns the items of the page.
func (p *MembershipPlanList) PageData() []MembershipPlan { return p.Data }

// PageNextCursor returns the cursor of the next page; nil on the last.
func (p *MembershipPlanList) PageNextCursor() *string { return p.NextCursor }

type MembershipRenew struct {
	// How the fee is paid. `cash`, `bank_transfer`, `card` and `other`: your
	// system already collected it, and Wonkka writes the payment down and
	// extends the membership. `online`: Wonkka sends the customer a payment
	// link on WhatsApp, and the period is extended when they pay.
	// `online_transfer` does the same with a transfer to the business's account
	// at Cresium, which Wonkka confirms by itself. A membership on automatic
	// debit is charged by Mercado Pago each period: renewing it here ends that
	// debit, and an `online` fee paid on Mercado Pago starts a new one. One of:
	// cash, bank_transfer, card, other, online, online_transfer.
	PaymentMethod string `json:"payment_method"`
	// Whether this fee is let off the plan's late fee. Left out, a fee paid
	// late adds it.
	WaiveLateFee *bool `json:"waive_late_fee,omitempty"`
}

type MembershipScheduleSlotsItem struct {
	// The weekly schedule, from `GET /class-schedules`.
	ScheduleID string `json:"schedule_id"`
	// One of the schedule's days, from 0 (Sunday) to 6 (Saturday).
	Weekday int64 `json:"weekday"`
}

type MembershipSchedule struct {
	// Every day and time the member keeps after this request. Empty drops them
	// all.
	Slots []MembershipScheduleSlotsItem `json:"slots"`
}

type MessageMedia struct {
	// One of: audio, document, image, video.
	Kind     string  `json:"kind"`
	MimeType *string `json:"mime_type"`
	Filename *string `json:"filename"`
	// The link the panel opens the file with. It answers a member of the team
	// signed in to Wonkka, not an API key.
	URL string `json:"url"`
}

// Message is one WhatsApp message of a conversation.
type Message struct {
	ID             string `json:"id"`
	Object         string `json:"object"`
	ConversationID string `json:"conversation_id"`
	// `inbound` came from the customer, `outbound` went to them. One of:
	// inbound, outbound.
	Direction string `json:"direction"`
	// Who wrote it. One of: customer, assistant, team.
	Sender string `json:"sender"`
	// The person of the team who wrote it, when one did from the panel.
	Author *string `json:"author"`
	// WhatsApp's kind of message: `text`, `image`, `audio`, `video`,
	// `document`, `interactive`, `template`, `reaction` and others.
	Type string `json:"type"`
	// What it says, as the panel shows it: the text, a media file's caption, a
	// reaction's emoji. Empty for media sent alone.
	Text string `json:"text"`
	// The file it carries. Null for a text.
	Media *MessageMedia `json:"media"`
	// How far it got, as WhatsApp reports it: `received` for an inbound one;
	// `accepted`, `sent`, `delivered`, `read` or `failed` for an outbound one.
	Status *string `json:"status"`
	// A moment in UTC, in ISO 8601.
	CreatedAt string `json:"created_at"`
}

type MessageList struct {
	Object string    `json:"object"`
	Data   []Message `json:"data"`
	// Send it as `cursor` to read the next page. Null on the last page.
	NextCursor *string `json:"next_cursor"`
}

// PageData returns the items of the page.
func (p *MessageList) PageData() []Message { return p.Data }

// PageNextCursor returns the cursor of the next page; nil on the last.
func (p *MessageList) PageNextCursor() *string { return p.NextCursor }

type MessageSend struct {
	// What to tell the customer, as plain text.
	Text string `json:"text"`
}

// Money is an amount of money.
type Money struct {
	// The amount in the currency's minor unit, as an integer: 140000 is
	// 1,400.00.
	Amount int64 `json:"amount"`
	// ISO 4217 currency code.
	Currency string `json:"currency"`
}

// OptionAnswerAvailability is whether an answer of a product option can be
// ordered now.
type OptionAnswerAvailability struct {
	ID     string `json:"id"`
	Object string `json:"object"`
	// The option the answer belongs to.
	OptionID  string `json:"option_id"`
	Label     string `json:"label"`
	Available bool   `json:"available"`
}

type OptionAnswerAvailabilityList struct {
	Object string                     `json:"object"`
	Data   []OptionAnswerAvailability `json:"data"`
	// Send it as `cursor` to read the next page. Null on the last page.
	NextCursor *string `json:"next_cursor"`
}

// PageData returns the items of the page.
func (p *OptionAnswerAvailabilityList) PageData() []OptionAnswerAvailability { return p.Data }

// PageNextCursor returns the cursor of the next page; nil on the last.
func (p *OptionAnswerAvailabilityList) PageNextCursor() *string { return p.NextCursor }

type OptionAnswerAvailabilityRequestAnswersItem struct {
	// The answer's `id`, as the product's `options` list it.
	ID string `json:"id"`
	// `false` marks it sold out: no order takes it, on WhatsApp, in the panel
	// or here, until it is `true` again.
	Available bool `json:"available"`
}

type OptionAnswerAvailabilityRequest struct {
	Answers []OptionAnswerAvailabilityRequestAnswersItem `json:"answers"`
}

type OrderFulfillmentCoordinates struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

type OrderFulfillmentDeliveryWindow struct {
	// The delivery slot it was placed in.
	SlotID string `json:"slot_id"`
	Name   string `json:"name"`
	// A moment in UTC, in ISO 8601.
	StartsAt string `json:"starts_at"`
	// A moment in UTC, in ISO 8601.
	EndsAt string `json:"ends_at"`
}

type OrderFulfillment struct {
	// How it reaches the customer; `dine_in` is eaten at a table of the
	// location. One of: pickup, delivery, shipping, dine_in.
	Mode string `json:"mode"`
	// Where the order is on its way to the customer. One of: pending, accepted,
	// preparing, ready, delivering, delivered, canceled.
	Status string `json:"status"`
	// When the customer asked for it; null is as soon as possible.
	ScheduledFor *string `json:"scheduled_for"`
	Address      *string `json:"address"`
	// Where it goes on the map, when the customer shared their location on
	// WhatsApp. Null when only an address was written.
	Coordinates *OrderFulfillmentCoordinates `json:"coordinates"`
	// Floor, apartment and what the courier needs to know.
	Notes *string `json:"notes"`
	// The window the delivery goes in, for a business that delivers at set
	// times. Null for any other order.
	DeliveryWindow *OrderFulfillmentDeliveryWindow `json:"delivery_window"`
}

type OrderCustomer struct {
	ID         string  `json:"id"`
	ExternalID *string `json:"external_id"`
	Name       *string `json:"name"`
	Phone      *string `json:"phone"`
}

type OrderItemsItemAnswersItem struct {
	// The answer of the product's option. Null when the business deleted it
	// since.
	AnswerID *string `json:"answer_id"`
	// What was asked, as it read when the order was placed.
	Question string `json:"question"`
	// What was answered, as it read then.
	Answer string `json:"answer"`
	// How many units of the line took it.
	Quantity int64 `json:"quantity"`
	// What it added to each unit, already inside `unit_price`.
	Surcharge Money `json:"surcharge"`
}

type OrderItemsItemComponentsItem struct {
	ProductID  string  `json:"product_id"`
	ExternalID *string `json:"external_id"`
	Name       string  `json:"name"`
	// Units the whole line delivers of it.
	Quantity int64 `json:"quantity"`
}

type OrderItemsItem struct {
	ID        string  `json:"id"`
	ProductID *string `json:"product_id"`
	// Your code for the product, as it is now.
	ExternalID *string `json:"external_id"`
	// The item whose answer added this product to the order. Null for a product
	// the customer ordered.
	ParentItemID *string `json:"parent_item_id"`
	// The product's name when the order was placed.
	Name     string `json:"name"`
	Quantity int64  `json:"quantity"`
	// What a unit costs for the way the order is paid, before any discount.
	ListUnitPrice Money `json:"list_unit_price"`
	UnitPrice     Money `json:"unit_price"`
	// What a promotion or the discount code took off the line. `total` already
	// has it taken off.
	Discount Money   `json:"discount"`
	Total    Money   `json:"total"`
	Notes    *string `json:"notes"`
	// What the line answered to the product's options. A product an answer
	// added is an item of its own.
	Answers []OrderItemsItemAnswersItem `json:"answers"`
	// What a bundle delivers: the products inside it, which carry no price of
	// their own. Empty for any other product.
	Components []OrderItemsItemComponentsItem `json:"components"`
}

type OrderPromotionsItem struct {
	ID *string `json:"id"`
	// As the promotion read when the order was priced.
	Name string `json:"name"`
	// What it took off the order.
	Amount Money `json:"amount"`
}

type OrderDiningTable struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type OrderDining struct {
	// The table it is taken to. Null until they sit down, and on a bill at no
	// table.
	Table *OrderDiningTable `json:"table"`
	// The table bill it is on. Null until they sit down.
	BillID *string `json:"bill_id"`
	// The table reservation it was ordered ahead for.
	ReservationID *string `json:"reservation_id"`
}

// Order is products a customer ordered.
type Order struct {
	ID     string `json:"id"`
	Object string `json:"object"`
	// The order's number, as the business and the customer read it.
	Reference string `json:"reference"`
	// Your own id for it, when your system created it through the API.
	ExternalID *string `json:"external_id"`
	LocationID string  `json:"location_id"`
	// `pending_payment` waits for the customer to pay; `confirmed` is an order
	// to prepare; `completed` was delivered; `canceled` and `expired` will not
	// happen. One of: pending_payment, confirmed, completed, canceled, expired.
	Status      string           `json:"status"`
	Fulfillment OrderFulfillment `json:"fulfillment"`
	Customer    *OrderCustomer   `json:"customer"`
	Items       []OrderItemsItem `json:"items"`
	Subtotal    Money            `json:"subtotal"`
	Discount    Money            `json:"discount"`
	// The discount code the order was priced with. Null when none was used, or
	// when promotions saved more: they never add up.
	DiscountCode *string `json:"discount_code"`
	// The promotions behind `discount`. Empty when a code or nothing applied.
	Promotions  []OrderPromotionsItem `json:"promotions"`
	DeliveryFee Money                 `json:"delivery_fee"`
	Total       Money                 `json:"total"`
	// What the business collected and still keeps, online or by hand:
	// everything collected less `refunded`.
	Paid Money `json:"paid"`
	// What was given back to the customer, of what they had paid.
	Refunded Money `json:"refunded"`
	// What is still owed: `total` less everything collected, which is `paid`
	// plus `refunded`, and never below 0. A refund does not reopen the debt:
	// paid in full and then refunded in full, it reads `paid` 0, `refunded` the
	// total and `balance` 0.
	Balance Money `json:"balance"`
	// How the customer chose to pay. `cash` is paid when the order is picked up
	// or delivered. One of: online, online_transfer, bank_transfer, cash.
	PaymentMethod *string `json:"payment_method"`
	Notes         *string `json:"notes"`
	// Where the order came from: WhatsApp, the panel (`dashboard`), the
	// in-store counter, an import, this API or Wonkka itself. One of: whatsapp,
	// dashboard, counter, import, api, system.
	Source string `json:"source"`
	// Where it is eaten, for a `dine_in` order. Null for any other.
	Dining *OrderDining `json:"dining"`
	// A moment in UTC, in ISO 8601.
	CreatedAt string `json:"created_at"`
	// A moment in UTC, in ISO 8601.
	UpdatedAt   string  `json:"updated_at"`
	ConfirmedAt *string `json:"confirmed_at"`
	// When the business took the order to prepare it.
	AcceptedAt *string `json:"accepted_at"`
	// When it was ready to be picked up or sent.
	ReadyAt *string `json:"ready_at"`
	// When it was handed to the customer.
	DeliveredAt *string `json:"delivered_at"`
	CanceledAt  *string `json:"canceled_at"`
	// Why the business cancelled it, as the customer was told. Null for an
	// order that is not cancelled, or that the customer cancelled.
	CancellationReason *string `json:"cancellation_reason"`
	CompletedAt        *string `json:"completed_at"`
}

type OrderCancel struct {
	// Why it was cancelled. The customer is told this reason.
	Reason string `json:"reason"`
	// Whether the customer is told on WhatsApp. Left out, they are.
	NotifyCustomer *bool `json:"notify_customer,omitempty"`
}

// OrderChange is what a change did to an order and to what it owes.
type OrderChange struct {
	Object string `json:"object"`
	// `false` when the request left the order as it was: nothing was written
	// and nobody was told.
	Changed bool `json:"changed"`
	// Whether its lines or its delivery fee were priced again. A new address or
	// new notes alone change no price.
	Repriced bool `json:"repriced"`
	// What the order added up to before the change.
	PreviousTotal Money `json:"previous_total"`
	Total         Money `json:"total"`
	// What was already collected for the order.
	Paid Money `json:"paid"`
	// What is still owed after the change. A higher total leaves more owed;
	// nothing is charged by this call.
	Outstanding Money `json:"outstanding"`
	// What was collected over the new total. It is not refunded by this call:
	// the team decides and refunds it from the panel.
	Overpaid Money `json:"overpaid"`
	// What the change did to the order's payment request. `none`: no request
	// was payable. `unchanged`: one is, and the total did not move. `replaced`:
	// the request for the previous total was called off (its link no longer
	// works) and the order was asked for again for the new total; the customer
	// is sent the new link. `failed`: the previous request was called off and
	// the change was saved, but the new link could not be created, so the order
	// has no payment request: ask for it again or record the payment. One of:
	// none, unchanged, replaced, failed.
	PaymentRequest string `json:"payment_request"`
	// Where the customer pays the new request, when `payment_request` is
	// `replaced` and it was asked for online. Null otherwise.
	CheckoutURL *string `json:"checkout_url"`
	// Whether the customer was told of the change on WhatsApp: a message with
	// what the order has now, its total and, when it moved, where it goes.
	// `false` when nothing changed, when `notify_customer` was `false`, when
	// the business turned that message off, when the customer has no WhatsApp
	// the business can write to or asked not to be written to, or when their
	// last message to the business is more than 24 hours old.
	CustomerNotified bool  `json:"customer_notified"`
	Order            Order `json:"order"`
}

type OrderCreateItemsItemAnswersItem struct {
	// The `id` of an answer of one of the product's `options`.
	AnswerID string `json:"answer_id"`
	// How many units of the line take it. Left out, all of them.
	Quantity *int64 `json:"quantity,omitempty"`
}

type OrderCreateItemsItem struct {
	// The product's `id`, or `ext:` followed by your `external_id`.
	ProductID string  `json:"product_id"`
	Quantity  int64   `json:"quantity"`
	Notes     *string `json:"notes,omitempty"`
	// The answers to the product's `options`. An option left unanswered takes
	// its default; a required one without a default must be answered.
	Answers *[]OrderCreateItemsItemAnswersItem `json:"answers,omitempty"`
}

type OrderCreateFulfillment struct {
	// How it reaches the customer. Left out, the way the business uses by
	// default. One of: pickup, delivery, shipping.
	Mode *string `json:"mode,omitempty"`
	// Where it goes; required for a delivery or a shipment.
	Address *string `json:"address,omitempty"`
	// Floor, apartment and what the courier needs to know.
	Notes *string `json:"notes,omitempty"`
	// When the customer wants it, in UTC. Left out, as soon as possible.
	ScheduledFor *string `json:"scheduled_for,omitempty"`
	// The delivery zone the address is in, from `GET /delivery-options`. It can
	// set the delivery fee. Only for a delivery.
	DeliveryZoneID *string `json:"delivery_zone_id,omitempty"`
	// The delivery slot the customer picked, from `GET /delivery-options`.
	// Required for a delivery when the business delivers at set times; it takes
	// the place of `scheduled_for`.
	DeliverySlotID *string `json:"delivery_slot_id,omitempty"`
	// The day the slot is taken on, as `YYYY-MM-DD` in the location's time
	// zone. Left out, today when the business only takes orders for the same
	// day.
	DeliveryDate *string `json:"delivery_date,omitempty"`
}

type OrderCreate struct {
	// Your own id for the order. Sending the same one again creates nothing new
	// and answers with the order already placed, so a retry is safe. An id
	// another kind of record holds, or a record outside the key's location, is
	// refused with `request.invalid` on `external_id`; so is the same id sent
	// for a different customer by a key without `orders:read`.
	ExternalID *string `json:"external_id,omitempty"`
	// Who orders: the customer's `id`, or `ext:` followed by your
	// `external_id`. Create the customer first with `PUT /customers/{id}`.
	CustomerID  string                  `json:"customer_id"`
	Items       []OrderCreateItemsItem  `json:"items"`
	Fulfillment *OrderCreateFulfillment `json:"fulfillment,omitempty"`
	// How the customer will pay, among the ways the business takes. Left out,
	// the only way it takes; with several, one is required. One of: online,
	// online_transfer, bank_transfer, cash.
	PaymentMethod *string `json:"payment_method,omitempty"`
	DiscountCode  *string `json:"discount_code,omitempty"`
	Notes         *string `json:"notes,omitempty"`
	// Whether the customer is told on WhatsApp that the order was received.
	// Left out, they are. An order that has to be paid ahead asks for its
	// payment either way.
	NotifyCustomer *bool `json:"notify_customer,omitempty"`
	// For a point of sale the team operates: `true` takes the order as the team
	// would at the counter, even while intake is paused or under the minimum.
	// Left out, `false`: the order is the customer's own, and those two rules
	// refuse it with `order.rejected`. Every other rule (prices, stock, opening
	// hours, what is paid ahead) applies either way.
	OverrideRules *bool `json:"override_rules,omitempty"`
}

type OrderDelay struct {
	// How much later than it was promised.
	Minutes int64 `json:"minutes"`
	// Why it runs late. The customer is told this reason.
	Reason string `json:"reason"`
}

type OrderList struct {
	Object string  `json:"object"`
	Data   []Order `json:"data"`
	// Send it as `cursor` to read the next page. Null on the last page.
	NextCursor *string `json:"next_cursor"`
}

// PageData returns the items of the page.
func (p *OrderList) PageData() []Order { return p.Data }

// PageNextCursor returns the cursor of the next page; nil on the last.
func (p *OrderList) PageNextCursor() *string { return p.NextCursor }

// OrderPaymentAmount is what was collected. Left out, it is everything the
// order still owes.
type OrderPaymentAmount struct {
	Amount   int64  `json:"amount"`
	Currency string `json:"currency"`
}

type OrderPayment struct {
	// How the customer paid. One of: cash, bank_transfer, card, other.
	Method string `json:"method"`
	// What was collected. Left out, it is everything the order still owes.
	Amount *OrderPaymentAmount `json:"amount,omitempty"`
	// Your id for the payment. Sending the same one again records nothing new,
	// so a retry is safe.
	ExternalID *string `json:"external_id,omitempty"`
	Note       *string `json:"note,omitempty"`
	// Whether the customer gets the receipt on WhatsApp. Left out, the
	// business's own rule decides.
	NotifyCustomer *bool `json:"notify_customer,omitempty"`
}

type OrderProgress struct {
	// The step the order reached. Orders only move forward; `delivering` is for
	// deliveries alone, and `pending` is only where an `undo` goes back to. One
	// of: pending, accepted, preparing, ready, delivering, delivered.
	Status string `json:"status"`
	// `true` takes back the last move made by mistake: `status` is then the
	// step the order was at before it. It only works for a moment, until the
	// customer is told about the move, and tells them nothing.
	Undo *bool `json:"undo,omitempty"`
	// Whether the customer is told on WhatsApp. Left out, they are. A move made
	// without telling them cannot be taken back with `undo`.
	NotifyCustomer *bool `json:"notify_customer,omitempty"`
}

type OrderQuoteFulfillment struct {
	// One of: pickup, delivery, shipping, dine_in.
	Mode string `json:"mode"`
	// When the order would be for; null is as soon as possible.
	ScheduledFor *string `json:"scheduled_for"`
}

type OrderQuoteItemsItem struct {
	ProductID string `json:"product_id"`
	Name      string `json:"name"`
	Quantity  int64  `json:"quantity"`
	// What a unit costs for the way the order is paid, before any discount.
	ListUnitPrice Money `json:"list_unit_price"`
	UnitPrice     Money `json:"unit_price"`
	// What a promotion or the discount code takes off the line.
	Discount Money `json:"discount"`
	Total    Money `json:"total"`
}

type OrderQuotePromotionsItem struct {
	ID     *string `json:"id"`
	Name   string  `json:"name"`
	Amount Money   `json:"amount"`
}

type OrderQuoteBlockedByItem struct {
	// `intake_paused`: the business is not taking orders now. `below_minimum`:
	// what goes to an address adds up to less than the minimum. `off_menu`:
	// something in it is only sold at other hours (`menu_hours` in the order
	// settings). One of: intake_paused, below_minimum, off_menu.
	Reason string `json:"reason"`
	// The reason as `order.rejected` would say it, in the workspace's language.
	Detail string `json:"detail"`
}

type OrderQuoteDelivery struct {
	// Whether the order reached free delivery.
	Free bool `json:"free"`
	// From what amount of products it is free; null: never.
	FreeFrom *Money `json:"free_from"`
	// What is still missing to reach free delivery.
	MissingForFree Money `json:"missing_for_free"`
	// What the products must add up to; null: no minimum.
	Minimum *Money `json:"minimum"`
	// What is missing to that minimum; 0 when reached. Above 0 the order is not
	// taken, by the assistant or by `POST /orders`, unless it is sent with
	// `override_rules`.
	ShortOfMinimum Money `json:"short_of_minimum"`
}

// OrderQuote is what an order would cost, without placing it.
type OrderQuote struct {
	Object      string                `json:"object"`
	LocationID  string                `json:"location_id"`
	Fulfillment OrderQuoteFulfillment `json:"fulfillment"`
	// The lines the order would have. A product an answer adds is a line of its
	// own, and a line whose units answer differently is split.
	Items    []OrderQuoteItemsItem `json:"items"`
	Subtotal Money                 `json:"subtotal"`
	Discount Money                 `json:"discount"`
	// The discount code it is priced with, when it applies.
	DiscountCode *string `json:"discount_code"`
	// A valid code that was sent and not used, because the promotions save the
	// customer more.
	DiscountCodeSetAside *string                    `json:"discount_code_set_aside"`
	Promotions           []OrderQuotePromotionsItem `json:"promotions"`
	DeliveryFee          Money                      `json:"delivery_fee"`
	Total                Money                      `json:"total"`
	// The way of paying it is priced for. One of: online, online_transfer,
	// bank_transfer, cash.
	PaymentMethod *string `json:"payment_method"`
	// Whether the order has to be paid before it is prepared: it would be
	// created as `pending_payment`.
	PaymentRequired bool `json:"payment_required"`
	// Why `POST /orders` would refuse this order as it was sent, though it has
	// a price. Empty when it would be taken, and always empty when it was sent
	// with `override_rules`.
	BlockedBy []OrderQuoteBlockedByItem `json:"blocked_by"`
	// The delivery's terms, for an order that goes to an address. Null for a
	// pickup.
	Delivery *OrderQuoteDelivery `json:"delivery"`
}

type OrderReschedule struct {
	// The new moment the customer gets it, in UTC, inside the location's
	// opening hours.
	ScheduledFor string `json:"scheduled_for"`
	// Whether the customer is told on WhatsApp. Left out, they are.
	NotifyCustomer *bool `json:"notify_customer,omitempty"`
}

type OrderSettingsMenuHoursItemHours struct {
	StartTime string `json:"start_time"`
	EndTime   string `json:"end_time"`
}

type OrderSettingsMenuHoursItem struct {
	Name string `json:"name"`
	// The days it runs on in the location's week, 0 being Sunday.
	Weekdays    []int64                         `json:"weekdays"`
	Hours       OrderSettingsMenuHoursItemHours `json:"hours"`
	ProductIDs  []string                        `json:"product_ids"`
	CategoryIDs []string                        `json:"category_ids"`
}

// OrderSettingsIntake is whether orders are being taken right now.
type OrderSettingsIntake struct {
	// Whether the business stopped taking orders for now. Meanwhile the
	// assistant takes none and `POST /orders` answers `order.rejected`, unless
	// the order is sent with `override_rules`.
	Paused bool `json:"paused"`
	// When the pause lifts by itself; null while not paused, or until someone
	// resumes it.
	PausedUntil *string `json:"paused_until"`
}

// OrderSettings is how a location takes orders.
type OrderSettings struct {
	Object     string `json:"object"`
	LocationID string `json:"location_id"`
	// The ways an order reaches the customer here. One of: pickup, delivery,
	// shipping.
	FulfillmentModes []string `json:"fulfillment_modes"`
	// The one an order takes when it names none. One of: pickup, delivery,
	// shipping.
	DefaultFulfillmentMode string `json:"default_fulfillment_mode"`
	// Whether orders are only taken for today; otherwise they can be scheduled
	// for a later day.
	SameDayOnly bool `json:"same_day_only"`
	// What a delivery costs where a zone or a slot does not say otherwise.
	DeliveryFee Money `json:"delivery_fee"`
	// What a delivery's products must add up to; null is no minimum. A zone may
	// set its own.
	MinimumOrder *Money `json:"minimum_order"`
	// From what amount of products the delivery is free; null is never.
	FreeDeliveryFrom *Money `json:"free_delivery_from"`
	// The ways an order can be paid here. `cash` is paid when it is picked up
	// or delivered, never for a shipment. One of: online, online_transfer,
	// bank_transfer, cash.
	PaymentMethods []string `json:"payment_methods"`
	// Parts of the catalog only sold at some hours, on the location's clock. A
	// product in several is sold during each; one in none, at any time.
	MenuHours []OrderSettingsMenuHoursItem `json:"menu_hours"`
	// Whether orders are being taken right now.
	Intake OrderSettingsIntake `json:"intake"`
}

type OrderUpdateItemsItemAnswersItem struct {
	// The `id` of an answer of one of the product's `options`.
	AnswerID string `json:"answer_id"`
	// How many units of the line take it. Left out, all of them.
	Quantity *int64 `json:"quantity,omitempty"`
}

type OrderUpdateItemsItem struct {
	// The product's `id`, or `ext:` followed by your `external_id`.
	ProductID string  `json:"product_id"`
	Quantity  int64   `json:"quantity"`
	Notes     *string `json:"notes,omitempty"`
	// The answers to the product's `options`. An option left unanswered takes
	// its default; a required one without a default must be answered.
	Answers *[]OrderUpdateItemsItemAnswersItem `json:"answers,omitempty"`
}

type OrderUpdateFulfillment struct {
	// Where it goes now, for a delivery or a shipment. On its own it changes no
	// price.
	Address *string `json:"address,omitempty"`
	// Floor, apartment and what the courier needs to know, for a delivery.
	// `null` or an empty text clears them.
	Notes Nullable[string] `json:"notes,omitempty"`
	// The delivery zone it goes to now, from `GET /delivery-options`: the
	// delivery fee is ruled again for it, free delivery included. Left out, the
	// order keeps the fee it was taken with. Only for a delivery that is not in
	// a delivery slot.
	DeliveryZoneID *string `json:"delivery_zone_id,omitempty"`
}

type OrderUpdate struct {
	// The lines the order has from now on: every product it keeps, with its
	// quantity and answers, and any it adds. A line left out is removed. Left
	// out altogether, the order's lines stay as they are.
	Items       *[]OrderUpdateItemsItem `json:"items,omitempty"`
	Fulfillment *OrderUpdateFulfillment `json:"fulfillment,omitempty"`
	// Whether the customer is told on WhatsApp. Left out, they are. The message
	// only goes out while they can be written to freely, within 24 hours of
	// their last message to the business: `customer_notified` says whether it
	// did.
	NotifyCustomer *bool `json:"notify_customer,omitempty"`
	// For a point of sale the team operates: `true` lets the change leave a
	// delivery under its minimum, as the team may. Left out, `false`: that is
	// refused with `order.rejected`.
	OverrideRules *bool `json:"override_rules,omitempty"`
}

type PaymentProviderDetailsCard struct {
	Brand *string `json:"brand"`
	// The last four digits, never more of the card.
	LastFour *string `json:"last_four"`
}

type PaymentProviderDetails struct {
	// How the provider says it was paid, in its own words: a card, or the bank
	// transfer of the country.
	MethodType *string `json:"method_type"`
	// The card it was paid with. Null otherwise.
	Card *PaymentProviderDetailsCard `json:"card"`
	// How many installments the payer chose.
	Installments *int64 `json:"installments"`
}

type PaymentSettlement struct {
	// The currency the business is settled in. Every amount here is in it.
	Currency string `json:"currency"`
	// What the payment was worth before the provider's fees.
	Gross Money `json:"gross"`
	// What the provider kept.
	Fees Money `json:"fees"`
	// What reaches the business. Null while the provider is still working it
	// out.
	Net *Money `json:"net"`
	// The net once refunds and chargebacks took theirs.
	NetAfterRefunds *Money `json:"net_after_refunds"`
	// The day the provider estimates the money can be withdrawn, as
	// `YYYY-MM-DD`.
	AvailableOn *string `json:"available_on"`
}

type PaymentPays struct {
	// One of: order, booking, enrollment, membership, work_order,
	// table_reservation.
	Type string `json:"type"`
	ID   string `json:"id"`
}

type PaymentTransfer struct {
	Alias *string `json:"alias"`
	Cvu   string  `json:"cvu"`
	// Who holds the CVU, as the customer's bank shows it before they send the
	// money.
	Holder *string `json:"holder"`
}

// Payment is money asked of a customer, or collected from them.
type Payment struct {
	ID         string `json:"id"`
	Object     string `json:"object"`
	LocationID string `json:"location_id"`
	// `pending` waits for the customer to pay; `pending_review` waits for the
	// team: a transfer the customer reported, or a charge to check with the
	// provider (it came for another amount, or twice); `paid` was collected;
	// `refund_processing` is being given back; `refunded` was given back in
	// full; `disputed` is a charge the customer contested; `failed`, `canceled`
	// and `expired` collected nothing. One of: pending, pending_review, paid,
	// refund_processing, refunded, disputed, failed, canceled, expired.
	Status string `json:"status"`
	// How it was paid: for a payment the team recorded, and for a live charge
	// the team took at the counter or in the panel (`card`, or `bank_transfer`
	// for a QR or CVU transfer). Null for one the customer paid online from a
	// link. One of: cash, bank_transfer, card, other.
	Method *string `json:"method"`
	// Who handled the money: `manual` was recorded by the team or by your
	// system, `cresium`, `mercado_pago` and `stripe` collected it into the
	// business's own account with them (a link the customer paid, or a live
	// charge at the counter), and `other` is a provider the business used
	// before. One of: manual, cresium, mercado_pago, stripe, other.
	Provider string `json:"provider"`
	// What part it pays: a `deposit` to hold a booking, the `full` amount, a
	// `recurring` fee of a membership, or an `adjustment` after a change. One
	// of: deposit, full, recurring, adjustment.
	Kind   string `json:"kind"`
	Amount Money  `json:"amount"`
	// How much of it was given back to the customer.
	Refunded Money `json:"refunded"`
	// What reached the business after the provider's fee. Null until the
	// provider settles it, and for a manual payment.
	Net *Money `json:"net"`
	// What the provider kept. Null while `net` is.
	Fee *Money `json:"fee"`
	// When the provider said the money was settled.
	SettledAt *string `json:"settled_at"`
	// What the provider says of how the customer paid, once it has it. Null for
	// a manual payment and while the provider has said nothing.
	ProviderDetails *PaymentProviderDetails `json:"provider_details"`
	// What the payment left the business, as its provider tells it. Null for a
	// manual payment and until the provider does.
	Settlement *PaymentSettlement `json:"settlement"`
	// Wonkka's own reference for the payment, the one the provider's records
	// carry.
	Reference string `json:"reference"`
	// Your id for the payment, when your system recorded it. Use it to address
	// the payment as `ext:<external_id>`.
	ExternalID *string `json:"external_id"`
	// What it pays for: an order, a booking, an enrollment, a membership, a
	// work order or the deposit of a table reservation, by its `id`. Null for a
	// payment asked for on its own.
	Pays       *PaymentPays `json:"pays"`
	CustomerID *string      `json:"customer_id"`
	// The invoice issued for it, when there is one.
	InvoiceID *string `json:"invoice_id"`
	// Where the customer pays, while the payment is `pending` and was asked for
	// online. Null otherwise, and for a transfer: see `transfer`.
	CheckoutURL *string `json:"checkout_url"`
	// How the customer pays a transfer to the business's CVU at Cresium, while
	// the payment is `pending`: the alias and CVU to give them as they are.
	// Null otherwise.
	Transfer *PaymentTransfer `json:"transfer"`
	// Until when it can be paid.
	ExpiresAt *string `json:"expires_at"`
	PaidAt    *string `json:"paid_at"`
	// A moment in UTC, in ISO 8601.
	CreatedAt string `json:"created_at"`
	// A moment in UTC, in ISO 8601.
	UpdatedAt string `json:"updated_at"`
}

type PaymentConfirm struct {
	// How the money arrived. Left out, `bank_transfer`. One of: cash,
	// bank_transfer, card, other.
	Method *string `json:"method,omitempty"`
	// Your id for the payment, such as the bank's own.
	ExternalID *string `json:"external_id,omitempty"`
	Note       *string `json:"note,omitempty"`
	// Whether the customer gets the receipt on WhatsApp. Left out, the
	// business's own rule decides.
	NotifyCustomer *bool `json:"notify_customer,omitempty"`
}

type PaymentList struct {
	Object string    `json:"object"`
	Data   []Payment `json:"data"`
	// Send it as `cursor` to read the next page. Null on the last page.
	NextCursor *string `json:"next_cursor"`
}

// PageData returns the items of the page.
func (p *PaymentList) PageData() []Payment { return p.Data }

// PageNextCursor returns the cursor of the next page; nil on the last.
func (p *PaymentList) PageNextCursor() *string { return p.NextCursor }

type PaymentReject struct {
	// Why the transfer is not taken. The customer reads it.
	Reason string `json:"reason"`
}

type PaymentRequest struct {
	// The order: its `id`, or `ext:` followed by your `external_id` to ask
	// payment for.
	OrderID *string `json:"order_id,omitempty"`
	// The booking: its `id`, or `ext:` followed by your `external_id` to ask
	// payment for.
	BookingID *string `json:"booking_id,omitempty"`
	// The enrollment, by its `id` to ask payment for.
	EnrollmentID *string `json:"enrollment_id,omitempty"`
	// The work order, by its `id` to ask payment for.
	WorkOrderID *string `json:"work_order_id,omitempty"`
}

type PaymentVoid struct {
	// Why it is annulled. The team reads it in the payment.
	Reason string `json:"reason"`
	// Whether what it paid for goes back to waiting for payment (`true`) or
	// stays confirmed (`false`). Left out, it stays confirmed.
	Reopen *bool `json:"reopen,omitempty"`
}

type ProductPaymentPricesItem struct {
	// One of: online, online_transfer, bank_transfer, cash.
	PaymentMethod string `json:"payment_method"`
	Price         Money  `json:"price"`
}

type ProductScheduledPrice struct {
	Price Money `json:"price"`
	// The day it holds from, as `YYYY-MM-DD` in the location's time zone.
	EffectiveOn string `json:"effective_on"`
}

type ProductComponentsItem struct {
	ProductID  string  `json:"product_id"`
	ExternalID *string `json:"external_id"`
	Name       string  `json:"name"`
	// Units of it in one bundle.
	Quantity int64 `json:"quantity"`
}

type ProductCategory struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type ProductSoldOut struct {
	// When it comes back by itself. Null: once someone says it is back.
	Until *string `json:"until"`
}

// Product is something the business sells.
type Product struct {
	ID         string `json:"id"`
	Object     string `json:"object"`
	LocationID string `json:"location_id"`
	// Your own code for the product (its SKU). Unique in the location. Use it
	// to address the product as `ext:<external_id>`.
	ExternalID *string `json:"external_id"`
	Name       string  `json:"name"`
	// Other names customers use for it; the WhatsApp assistant understands them
	// and its search finds it by them. Up to 8, 40 characters each.
	AlternateNames []string `json:"alternate_names"`
	Description    *string  `json:"description"`
	// A public link to the product's photo, as customers get it on WhatsApp. It
	// changes when the photo does. Null when it has none.
	ImageURL *string `json:"image_url"`
	// `item` is sold as is. `family` groups variants and is never sold itself.
	// `bundle` is sold at its own price and delivers other products. One of:
	// item, family, bundle.
	Kind string `json:"kind"`
	// The family this product is a variant of, if any.
	ParentID *string `json:"parent_id"`
	// What tells this variant apart inside its family.
	VariantLabel *string `json:"variant_label"`
	// The list price. Null when the product has no price yet.
	Price *Money `json:"price"`
	// Units on hand. Null when the product is not counted, or is sold by date.
	Stock *int64 `json:"stock"`
	// Units an order can still take: `stock` less what the orders being paid,
	// prepared or already delivered hold. For a bundle, what its own count and
	// its components' leave. Null when nothing limits it.
	Available *int64 `json:"available"`
	// What the product costs paid a certain way, where that differs from
	// `price`. Empty when it costs the same however it is paid.
	PaymentPrices []ProductPaymentPricesItem `json:"payment_prices"`
	// The next list price the business scheduled, which an order for that day
	// or later already pays. Null when none is scheduled.
	ScheduledPrice *ProductScheduledPrice `json:"scheduled_price"`
	// What one unit of a bundle delivers. Empty for any other product.
	Components []ProductComponentsItem `json:"components"`
	// The catalog category it is listed under.
	Category *ProductCategory `json:"category"`
	// Set while the business marked it as run out, whatever its `stock` says:
	// `available` is 0 meanwhile. Null when it is not. One that comes back by
	// itself sends no event.
	SoldOut *ProductSoldOut `json:"sold_out"`
	// Whether customers can be offered the product.
	Active bool `json:"active"`
	// Whether the business recommends it first.
	Featured bool `json:"featured"`
	// For food: who it suits, such as `gluten_free`, and the allergens it
	// contains, such as `contains_milk`. Empty means the business has not said,
	// never that it contains none. One of: gluten_free, vegan, vegetarian,
	// lactose_free, contains_gluten, contains_milk, contains_egg,
	// contains_fish, contains_shellfish, contains_peanuts, contains_nuts,
	// contains_soy, contains_sesame, contains_sulphites.
	FoodLabels []string `json:"food_labels"`
	// What the business asks about each unit ordered, such as its scent or
	// whether the customer brings a container. Send the answers picked in the
	// order's `items[].answers`. Empty when it asks nothing.
	Options []ProductOption `json:"options"`
	// A moment in UTC, in ISO 8601.
	CreatedAt string `json:"created_at"`
	// A moment in UTC, in ISO 8601.
	UpdatedAt string `json:"updated_at"`
}

type ProductAvailabilityList struct {
	Object string    `json:"object"`
	Data   []Product `json:"data"`
	// Send it as `cursor` to read the next page. Null on the last page.
	NextCursor *string `json:"next_cursor"`
}

// PageData returns the items of the page.
func (p *ProductAvailabilityList) PageData() []Product { return p.Data }

// PageNextCursor returns the cursor of the next page; nil on the last.
func (p *ProductAvailabilityList) PageNextCursor() *string { return p.NextCursor }

type ProductAvailabilityRequestProductsItem struct {
	// The product's `id`, or `ext:` followed by your `external_id`.
	ProductID string `json:"product_id"`
	// `false` marks it sold out: nobody can order it, on WhatsApp, the digital
	// menu, the counter or here. `true` puts it back.
	Available bool `json:"available"`
	// For one sold out: `today` puts it back by itself the next morning, at 6
	// on the location's clock; `back` waits until it is made available again.
	// Left out, `today`. One of: today, back.
	Until *string `json:"until,omitempty"`
}

type ProductAvailabilityRequest struct {
	Products []ProductAvailabilityRequestProductsItem `json:"products"`
}

type ProductDeleted struct {
	ID      string `json:"id"`
	Object  string `json:"object"`
	Deleted bool   `json:"deleted"`
}

type ProductList struct {
	Object string    `json:"object"`
	Data   []Product `json:"data"`
	// Send it as `cursor` to read the next page. Null on the last page.
	NextCursor *string `json:"next_cursor"`
}

// PageData returns the items of the page.
func (p *ProductList) PageData() []Product { return p.Data }

// PageNextCursor returns the cursor of the next page; nil on the last.
func (p *ProductList) PageNextCursor() *string { return p.NextCursor }

type ProductOptionAnswersItem struct {
	// Send it as `answer_id` when creating an order.
	ID string `json:"id"`
	// Your own id for the answer, unique in its option.
	ExternalID *string `json:"external_id"`
	Label      string  `json:"label"`
	// What it adds to the price of each unit that takes it.
	Surcharge Money `json:"surcharge"`
	// A product of the catalog the answer adds to the order, one per unit that
	// takes it, at that product's price.
	AddsProductID *string `json:"adds_product_id"`
	// Taken when the order does not answer the option.
	Default bool `json:"default"`
	// False while it ran out: an order cannot take it until the business turns
	// it back on.
	Available bool `json:"available"`
	// The section the answer is listed under, such as a family of flavors.
	Group *string `json:"group"`
}

// ProductOption is something the business asks about a product when it is
// ordered.
type ProductOption struct {
	ID string `json:"id"`
	// Your own id for the option, when you gave it one with `PUT
	// /products/{id}/options`.
	ExternalID *string `json:"external_id"`
	// The option's short name, as the business calls it.
	Name string `json:"name"`
	// What the customer is asked.
	Question string `json:"question"`
	// Whether an order must answer it. One with a default answer takes it when
	// the order sends none.
	Required bool `json:"required"`
	// How many answers a line may take. With 1, each unit takes one answer and
	// the units of a line may answer differently.
	MaxChoices int64                      `json:"max_choices"`
	Answers    []ProductOptionAnswersItem `json:"answers"`
}

type ProductOptionsSyncRequest struct {
	// Up to 20 options, by your ids.
	Options []ProductOptionWrite `json:"options"`
	// Left out, nothing you did not name is touched. `true` makes the request
	// the whole truth for what your system made: an option of the product you
	// did not name stops being asked for it, and is deleted when it has an
	// `external_id` and no other product or category uses it; an answer with an
	// `external_id` that you did not name is deleted from the options you sent.
	// Options and answers made in the panel, which have no `external_id`, are
	// never deleted.
	Replace *bool `json:"replace,omitempty"`
}

// ProductOptionWriteAnswersItemSurcharge is what it adds to the price of each
// unit that takes it. Not together with `adds_product_id`.
type ProductOptionWriteAnswersItemSurcharge struct {
	Amount int64 `json:"amount"`
	// Must be the workspace's currency.
	Currency string `json:"currency"`
}

type ProductOptionWriteAnswersItem struct {
	// Your own id for the answer, unique in its option. It decides which answer
	// is updated; a new one adds an answer.
	ExternalID string `json:"external_id"`
	// Required for a new answer.
	Label *string `json:"label,omitempty"`
	// What it adds to the price of each unit that takes it. Not together with
	// `adds_product_id`.
	Surcharge *ProductOptionWriteAnswersItemSurcharge `json:"surcharge,omitempty"`
	// A product sold as is that the answer adds to the order, one per unit that
	// takes it: its `id`, or `ext:` followed by your `external_id`. `null`
	// stops adding it.
	AddsProductID Nullable[string] `json:"adds_product_id,omitempty"`
	// Taken when the order does not answer the option.
	Default *bool `json:"default,omitempty"`
	// False while it ran out: kept, but no order can take it. Left out, a new
	// answer is available and an existing one keeps what it had.
	Available *bool `json:"available,omitempty"`
	// The section the answer is listed under, such as a family of flavors.
	// `null` takes it out of its section.
	Group Nullable[string] `json:"group,omitempty"`
}

type ProductOptionWrite struct {
	// Your own id for the option, unique in the location. It decides which
	// option is updated; a new one creates an option.
	ExternalID string `json:"external_id"`
	// The option's short name, as the business calls it. Required for a new
	// option.
	Name *string `json:"name,omitempty"`
	// What the customer is asked. Required for a new option.
	Question *string `json:"question,omitempty"`
	// Whether an order must answer it. True for a new option when left out.
	Required *bool `json:"required,omitempty"`
	// How many answers a line may take; 1 for a new option when left out.
	MaxChoices *int64 `json:"max_choices,omitempty"`
	// How many answers this product takes, when it is not the option's
	// `max_choices`: a 1/4 kg takes 3 flavors where the kilo takes 4. Only with
	// several answers allowed. `null` goes back to the option's own; left out,
	// it stays as it is.
	ProductMaxChoices Nullable[int64] `json:"product_max_choices,omitempty"`
	// The answers to add or update, by your ids. A new option needs at least
	// one.
	Answers *[]ProductOptionWriteAnswersItem `json:"answers,omitempty"`
}

type ProductStockAdjustRequest struct {
	// Units that came in (positive) or went out (negative). The product's count
	// moves by this much, whatever it is now.
	Delta int64 `json:"delta"`
	// Why. `received`: stock came in. `sold_elsewhere`: units sold outside
	// Wonkka, at a counter or another channel. `damaged`: broken, expired or
	// lost. `count`: a recount found a difference. `correction`: anything else.
	// One of: received, sold_elsewhere, damaged, correction, count.
	Reason string `json:"reason"`
	// A line the team reads in the product's stock history.
	Note *string `json:"note,omitempty"`
	// Your own id for the adjustment. Sending the same one again for the
	// product moves nothing and answers with the product as it is, so a retry
	// is safe.
	ExternalID *string `json:"external_id,omitempty"`
}

// ProductSync is what a sync changed.
type ProductSync struct {
	Object string `json:"object"`
	// Products that did not exist.
	Created int64 `json:"created"`
	// Products that were changed.
	Updated int64 `json:"updated"`
	// Products left as they were; each result says why.
	Skipped int64 `json:"skipped"`
	// Images Wonkka is copying in the background.
	ImagesQueued int64 `json:"images_queued"`
	// One per product sent, in the order they were sent.
	Results []ProductSyncResult `json:"results"`
}

type ProductSyncRequest struct {
	// From 1 to 100 products.
	Products []ProductWrite `json:"products"`
}

type ProductSyncResult struct {
	ExternalID string `json:"external_id"`
	// The product's id in Wonkka; null when it was skipped.
	ID *string `json:"id"`
	// One of: created, updated, skipped.
	Status string `json:"status"`
	// Why it was skipped. `name_and_price_required`: the code is new and a
	// product cannot be created without both (a family needs its name).
	// `is_a_family`: the code belongs to a family, which groups variants and is
	// not sold itself. `not_a_family`: it was sent as a family and the code
	// belongs to a product. `advanced_catalog_required`: families, variants and
	// bundles need the advanced catalog, which the workspace does not have.
	// `parent_rejected`: no family has that `parent_external_id`, or another of
	// its variants already has the label. `in_use`: it cannot be withdrawn
	// while an answer of a product option adds it to orders.
	// `components_rejected`: a bundle's `components` name a product that does
	// not exist, a family, another bundle, a product sold by date or the bundle
	// itself, or a product that is not a bundle yet was sent as one without
	// them. `cannot_be_bundle`: the product is sold by date, or another bundle
	// delivers it. `external_id_taken`: the code belongs to a service or a
	// class of the location. One of: name_and_price_required, is_a_family,
	// not_a_family, advanced_catalog_required, parent_rejected, in_use,
	// components_rejected, cannot_be_bundle, external_id_taken.
	Reason *string `json:"reason"`
	// True when a `stock` was sent for a product sold by date, whose stock
	// lives in each date.
	StockIgnored bool `json:"stock_ignored"`
}

// ProductWritePrice is the list price, in the minor unit. Required to create a
// product.
type ProductWritePrice struct {
	Amount int64 `json:"amount"`
	// Must be the workspace's currency.
	Currency string `json:"currency"`
}

type ProductWriteComponentsItem struct {
	// The product one bundle delivers: its `id`, or `ext:` followed by your
	// `external_id`. It may come earlier in the same request.
	ProductID string `json:"product_id"`
	// Units of it in one bundle.
	Quantity int64 `json:"quantity"`
}

type ProductWritePaymentPricesItemPrice struct {
	Amount int64 `json:"amount"`
	// Must be the workspace's currency.
	Currency string `json:"currency"`
}

type ProductWritePaymentPricesItem struct {
	// One of: online, online_transfer, bank_transfer, cash.
	PaymentMethod string                             `json:"payment_method"`
	Price         ProductWritePaymentPricesItemPrice `json:"price"`
}

type ProductWrite struct {
	// Your own code for the product. It decides which product is updated; a new
	// code creates one.
	ExternalID string `json:"external_id"`
	// Required to create a product.
	Name *string `json:"name,omitempty"`
	// Other names customers use for it; the WhatsApp assistant understands them
	// and its search finds it by them. Up to 8, 40 characters each. The list
	// replaces the one stored, without repeats or the name itself; send it
	// empty to clear them. Left out, they stay as they are.
	AlternateNames *[]string `json:"alternate_names,omitempty"`
	// The list price, in the minor unit. Required to create a product.
	Price *ProductWritePrice `json:"price,omitempty"`
	// Created when the location has no category by that name.
	Category *string `json:"category,omitempty"`
	// Units on hand; `null` stops counting. Left as it is when omitted, and for
	// products sold by date.
	Stock       Nullable[int64] `json:"stock,omitempty"`
	Description *string         `json:"description,omitempty"`
	// Whether the business recommends it first.
	Featured *bool `json:"featured,omitempty"`
	// For food: who it suits and the allergens it contains. The list replaces
	// the one it had; left out, it stays. A dish that is `gluten_free` cannot
	// also be `contains_gluten`. Families take none: each variant has its own.
	// One of: gluten_free, vegan, vegetarian, lactose_free, contains_gluten,
	// contains_milk, contains_egg, contains_fish, contains_shellfish,
	// contains_peanuts, contains_nuts, contains_soy, contains_sesame,
	// contains_sulphites.
	FoodLabels *[]string `json:"food_labels,omitempty"`
	// `false` withdraws the product: customers are no longer offered it, and
	// its history stays. `true` brings it back. Withdrawing a family withdraws
	// its variants.
	Active *bool `json:"active,omitempty"`
	// `family` creates or updates a family: a name that groups variants, with
	// no price or stock of its own. `bundle` creates a bundle or turns a
	// product into one: it is sold at its own price and delivers its
	// `components`. Left out, a product sold as is, and a bundle stays a
	// bundle. A product never becomes a family, nor a family a product. One of:
	// item, family, bundle.
	Kind *string `json:"kind,omitempty"`
	// What one unit of a bundle delivers, only with `kind` set to `bundle`. The
	// list replaces the one the bundle had; left out, a bundle keeps its
	// components. Each one is a product sold as is, counted from its own stock:
	// not a family, another bundle or a product sold by date.
	Components *[]ProductWriteComponentsItem `json:"components,omitempty"`
	// The `external_id` of the family this product is a variant of; the family
	// may come earlier in the same request. `null` takes it out of its family.
	// Left as it is when omitted.
	ParentExternalID Nullable[string] `json:"parent_external_id,omitempty"`
	// What tells this variant apart inside its family, unique in it. Only for a
	// product with a family.
	VariantLabel Nullable[string] `json:"variant_label,omitempty"`
	// What the product costs paid a certain way. The list replaces the one the
	// product had: send it empty to charge `price` however it is paid.
	PaymentPrices *[]ProductWritePaymentPricesItem `json:"payment_prices,omitempty"`
	// A public `http(s)` address of a JPEG or PNG. Wonkka copies it in the
	// background.
	ImageURL *string `json:"image_url,omitempty"`
}

type ProfessionalWorkingHoursItem struct {
	// The day of the week, from 0 (Sunday) to 6 (Saturday).
	DayOfWeek int64 `json:"day_of_week"`
	// When it opens, as `HH:MM` in the location's time zone.
	StartTime string `json:"start_time"`
	// When it closes, as `HH:MM` in the location's time zone.
	EndTime string `json:"end_time"`
}

// Professional is someone of the team who attends bookings.
type Professional struct {
	ID         string `json:"id"`
	Object     string `json:"object"`
	LocationID string `json:"location_id"`
	Name       string `json:"name"`
	// Other names customers call this person by; the WhatsApp assistant
	// understands them and its search finds the person by any of them. Up to 8,
	// 40 characters each.
	AlternateNames []string `json:"alternate_names"`
	// Their photo, when they have one.
	AvatarURL *string `json:"avatar_url"`
	// `active` takes bookings; `inactive` is on leave and takes none for now;
	// `archived` no longer works there. One of: active, inactive, archived.
	Status string `json:"status"`
	// The services this person attends.
	ServiceIDs []string `json:"service_ids"`
	// The hours they usually work each week, in the location's time zone: their
	// own when they have any, else the location's. Their hours changes (`GET
	// /hours-changes`) replace them on their dates, and on the dates of one of
	// the location's they work only what it leaves open. `GET
	// /services/{id}/availability` reads all of it.
	WorkingHours []ProfessionalWorkingHoursItem `json:"working_hours"`
}

type ProfessionalList struct {
	Object string         `json:"object"`
	Data   []Professional `json:"data"`
	// Send it as `cursor` to read the next page. Null on the last page.
	NextCursor *string `json:"next_cursor"`
}

// PageData returns the items of the page.
func (p *ProfessionalList) PageData() []Professional { return p.Data }

// PageNextCursor returns the cursor of the next page; nil on the last.
func (p *ProfessionalList) PageNextCursor() *string { return p.NextCursor }

// PromotionDiscount is what it does to each unit it applies to.
type PromotionDiscount struct {
	// `percentage` takes a share off each unit, `fixed` an amount off each
	// unit, and `price` sets what each unit costs. One of: percentage, fixed,
	// price.
	Type string `json:"type"`
	// The share taken off, for `percentage`: 10 is 10%.
	Percent *float64 `json:"percent"`
	// The amount off each unit for `fixed`, or the unit's price for `price`.
	Amount *Money `json:"amount"`
}

type PromotionHours struct {
	StartTime string `json:"start_time"`
	EndTime   string `json:"end_time"`
}

// Promotion is a discount the business gives without a code. Each line takes
// the one promotion that saves the most; promotions never add up with each
// other or with a discount code.
type Promotion struct {
	ID         string `json:"id"`
	Object     string `json:"object"`
	LocationID string `json:"location_id"`
	Name       string `json:"name"`
	// `active` applies to orders; `inactive` is switched off. One of: active,
	// inactive.
	Status string `json:"status"`
	// What it does to each unit it applies to.
	Discount PromotionDiscount `json:"discount"`
	// Whether it applies to every product; otherwise only to `product_ids` and
	// `category_ids`.
	AppliesToAll bool     `json:"applies_to_all"`
	ProductIDs   []string `json:"product_ids"`
	CategoryIDs  []string `json:"category_ids"`
	// Products inside what it targets that never take it; they still count
	// toward its minimums.
	ExcludedProductIDs  []string `json:"excluded_product_ids"`
	ExcludedCategoryIDs []string `json:"excluded_category_ids"`
	// Units of what it targets the order needs; 1 is any amount.
	MinQuantity int64 `json:"min_quantity"`
	// Units past which it stops; null is no limit.
	MaxQuantity *int64 `json:"max_quantity"`
	// What the products it targets must add up to; 0 is any amount.
	MinSubtotal Money `json:"min_subtotal"`
	// The ways of paying it runs for. Empty is any. One of: online,
	// online_transfer, bank_transfer, cash.
	PaymentMethods []string `json:"payment_methods"`
	// The days it runs on in the location's week, 0 being Sunday.
	Weekdays []int64 `json:"weekdays"`
	// The hours it runs at on those days, on the location's clock; null is all
	// day. Hours that end at or before they start go on past midnight.
	Hours *PromotionHours `json:"hours"`
	// When it applies, no other promotion runs on the same order.
	Exclusive bool `json:"exclusive"`
}

type PromotionList struct {
	Object string      `json:"object"`
	Data   []Promotion `json:"data"`
	// Send it as `cursor` to read the next page. Null on the last page.
	NextCursor *string `json:"next_cursor"`
}

// PageData returns the items of the page.
func (p *PromotionList) PageData() []Promotion { return p.Data }

// PageNextCursor returns the cursor of the next page; nil on the last.
func (p *PromotionList) PageNextCursor() *string { return p.NextCursor }

type QuoteCustomer struct {
	ID         string  `json:"id"`
	ExternalID *string `json:"external_id"`
	Name       *string `json:"name"`
	Phone      *string `json:"phone"`
}

// Quote is what the assistant quoted a customer before their order, kept as the
// PDF it sent.
type Quote struct {
	ID     string `json:"id"`
	Object string `json:"object"`
	// What the quote is called, as its PDF prints it.
	Reference  string `json:"reference"`
	LocationID string `json:"location_id"`
	// Who it was quoted for. Null for someone who was not a customer of the
	// business yet and never confirmed it.
	Customer *QuoteCustomer `json:"customer"`
	// What the quote adds up to. Before delivery when it was sent ahead of the
	// customer saying how they get their order.
	Total Money `json:"total"`
	// The order it became, once the customer confirmed it. Null until then.
	OrderID *string `json:"order_id"`
	// The quote as a PDF, as the customer received it. A public link: anyone
	// who has it opens it, without the API key.
	PdfURL string `json:"pdf_url"`
	// A moment in UTC, in ISO 8601.
	CreatedAt string `json:"created_at"`
}

type QuoteList struct {
	Object string  `json:"object"`
	Data   []Quote `json:"data"`
	// Send it as `cursor` to read the next page. Null on the last page.
	NextCursor *string `json:"next_cursor"`
}

// PageData returns the items of the page.
func (p *QuoteList) PageData() []Quote { return p.Data }

// PageNextCursor returns the cursor of the next page; nil on the last.
func (p *QuoteList) PageNextCursor() *string { return p.NextCursor }

// RecordRequestCustomer is whose it is. Their name and phone are read from `GET
// /customers/{id}`, with its own scope.
type RecordRequestCustomer struct {
	ID         string  `json:"id"`
	ExternalID *string `json:"external_id"`
}

// RecordRequestType is the record type.
type RecordRequestType struct {
	ID string `json:"id"`
	// What the business calls it. Null when the type is `restricted`.
	Name *string `json:"name"`
	// Whether only some of the team may read its records. Its name then stays
	// out of the API.
	Restricted bool `json:"restricted"`
}

// RecordRequest is a link a customer fills in a record from.
type RecordRequest struct {
	ID         string `json:"id"`
	Object     string `json:"object"`
	LocationID string `json:"location_id"`
	// Whose it is. Their name and phone are read from `GET /customers/{id}`,
	// with its own scope.
	Customer RecordRequestCustomer `json:"customer"`
	// Who it is about, when it is someone the customer books for, such as their
	// son. Null: the customer themselves.
	AttendeeName *string `json:"attendee_name"`
	// The record type.
	Type      RecordRequestType `json:"type"`
	BookingID *string           `json:"booking_id"`
	// `open` waits for the customer; `completed` was answered; `expired` ran
	// past `expires_at`; `canceled` was called off. One of: open, completed,
	// expired, canceled.
	Status string `json:"status"`
	// The page where the customer fills in and signs the record. Whoever has it
	// can answer for them: give it to the customer alone. Null once it is not
	// `open`.
	URL *string `json:"url"`
	// With `send`: `queued` is on its way on WhatsApp; `not_sent` could not go
	// (the customer has no WhatsApp here or opted out, or the business turned
	// that message off), so give them the `url` yourself. Null when it was not
	// asked to be sent. One of: queued, not_sent.
	Delivery *string `json:"delivery"`
	// A moment in UTC, in ISO 8601.
	ExpiresAt string `json:"expires_at"`
	// A moment in UTC, in ISO 8601.
	CreatedAt string `json:"created_at"`
}

type RecordRequestCreate struct {
	// Who is asked: the customer's `id`, or `ext:` followed by your
	// `external_id`.
	CustomerID string `json:"customer_id"`
	// Which record, from `GET /record-types`: one whose `customer_fills` is
	// true.
	RecordTypeID string `json:"record_type_id"`
	// The customer's booking it is for, by its `id` or `ext:` and your
	// `external_id`. The record then shows with that visit. When the booking is
	// for someone else (`attendee_name`), the record asked for is theirs.
	BookingID *string `json:"booking_id,omitempty"`
	// Whose record it is, when it is someone the customer books for and there
	// is no booking to say so. Leave it out with `booking_id`.
	AttendeeName *string `json:"attendee_name,omitempty"`
	// Whether Wonkka sends the link to the customer on WhatsApp. Left out or
	// `false`, nothing is sent and `url` is yours to give them.
	Send *bool `json:"send,omitempty"`
}

// RecordType is a kind of record the business keeps about its customers, with
// its rules. Its document and fields are not part of the API.
type RecordType struct {
	ID         string `json:"id"`
	Object     string `json:"object"`
	LocationID string `json:"location_id"`
	// What the business calls it. Null when the type is `restricted`: the panel
	// shows which one has this `id`.
	Name *string `json:"name"`
	// Whether only some of the team may read its records (managers, or who
	// wrote each one). Its name and its records stay out of the API; whether a
	// customer has it does not.
	Restricted bool `json:"restricted"`
	// `once`: one in force per customer, such as a medical clearance. `visit`:
	// an entry per visit, which is never asked for and never expires. One of:
	// once, visit.
	Frequency string `json:"frequency"`
	// Whether the customer fills it in from a link, which is what `POST
	// /record-requests` gives. Otherwise only the team does, in the panel.
	CustomerFills bool `json:"customer_fills"`
	// `never` expires; `months` after its date (`validity_months`); or on the
	// `date` written on each record. One of: never, months, date.
	Expiry string `json:"expiry"`
	// How long it is valid, when `expiry` is `months`.
	ValidityMonths *int64 `json:"validity_months"`
	// Whether the customer is asked for a new one on WhatsApp before it
	// expires.
	RemindsExpiry bool `json:"reminds_expiry"`
	// What a booking does when the customer has none in force. `ask` sends them
	// the link after booking. `require` refuses what the customer books on
	// their own until it is complete, with the assistant or with `POST
	// /bookings` (`booking.rejected`); the team still can, and so does
	// `override_rules`. An enrollment made with `POST /enrollments` is the
	// team's, and is not stopped. One of: none, ask, require.
	BookingRule string `json:"booking_rule"`
	// The services `booking_rule` is about. Null: every service, or no rule.
	BookingServiceIDs []string `json:"booking_service_ids"`
	// `block`: the door does not let in who has none in force
	// (`record_required` in an access check). One of: none, block.
	AccessRule string `json:"access_rule"`
	// A moment in UTC, in ISO 8601.
	CreatedAt string `json:"created_at"`
	// A moment in UTC, in ISO 8601.
	UpdatedAt string `json:"updated_at"`
}

type RecordTypeList struct {
	Object string       `json:"object"`
	Data   []RecordType `json:"data"`
	// Send it as `cursor` to read the next page. Null on the last page.
	NextCursor *string `json:"next_cursor"`
}

// PageData returns the items of the page.
func (p *RecordTypeList) PageData() []RecordType { return p.Data }

// PageNextCursor returns the cursor of the next page; nil on the last.
func (p *RecordTypeList) PageNextCursor() *string { return p.NextCursor }

// Refund is money of a payment that goes back to the customer.
type Refund struct {
	ID         string `json:"id"`
	Object     string `json:"object"`
	PaymentID  string `json:"payment_id"`
	LocationID string `json:"location_id"`
	// `pending` is on its way back to the customer; `completed` reached them;
	// `failed` did not go through; `in_review` waits for the team: to check it
	// with the provider. One of: pending, completed, failed, in_review.
	Status string `json:"status"`
	Amount Money  `json:"amount"`
	// Why the money goes back, as the team wrote it.
	Reason      string  `json:"reason"`
	RequestedAt *string `json:"requested_at"`
	CompletedAt *string `json:"completed_at"`
	// A moment in UTC, in ISO 8601.
	CreatedAt string `json:"created_at"`
	// A moment in UTC, in ISO 8601.
	UpdatedAt string `json:"updated_at"`
}

// RefundCreateAmount is how much goes back, in the payment's currency: a part
// of it. Left out, everything of the payment not given back yet.
type RefundCreateAmount struct {
	Amount   int64  `json:"amount"`
	Currency string `json:"currency"`
}

type RefundCreate struct {
	// How much goes back, in the payment's currency: a part of it. Left out,
	// everything of the payment not given back yet.
	Amount *RefundCreateAmount `json:"amount,omitempty"`
	// Why the money goes back. The team reads it in the payment.
	Reason string `json:"reason"`
}

type RefundList struct {
	Object string   `json:"object"`
	Data   []Refund `json:"data"`
	// Send it as `cursor` to read the next page. Null on the last page.
	NextCursor *string `json:"next_cursor"`
}

// PageData returns the items of the page.
func (p *RefundList) PageData() []Refund { return p.Data }

// PageNextCursor returns the cursor of the next page; nil on the last.
func (p *RefundList) PageNextCursor() *string { return p.NextCursor }

type RentalExtend struct {
	// How many periods to add, of the kind it was booked by (its `stay_unit`),
	// for a rental sold that way. Send this or `ends_at`.
	AddedUnits *int64 `json:"added_units,omitempty"`
	// When it ends now, in ISO 8601: one of the ends `GET
	// /bookings/{id}/extension` lists. The end the booking already has changes
	// nothing, so sending this again is safe.
	EndsAt *string `json:"ends_at,omitempty"`
	// Whether the customer is told on WhatsApp. Left out, they are.
	NotifyCustomer *bool `json:"notify_customer,omitempty"`
}

type RentalExtensionOptionsItem struct {
	// When it would end: what `POST /bookings/{id}/extend` takes as `ends_at`.
	EndsAt string `json:"ends_at"`
	// How many periods that adds; null for a rental by the hour.
	AddedUnits *int64 `json:"added_units"`
	// What that adds to the booking's total.
	Price Money `json:"price"`
}

// RentalExtension is until when a rental can be kept, and what that costs.
type RentalExtension struct {
	Object    string `json:"object"`
	BookingID string `json:"booking_id"`
	// When the rental ends now.
	EndsAt string `json:"ends_at"`
	// Every end it can be kept until, soonest first; empty when its unit is
	// taken right after.
	Options []RentalExtensionOptionsItem `json:"options"`
}

// RentalRate is another period a rental is sold by, at its own price.
type RentalRate struct {
	// What one period of this rate is. Neither the rental's own `unit` nor
	// another rate's. One of: day, night, week, half_month, month.
	Unit  string `json:"unit"`
	Price Money  `json:"price"`
	// The fewest periods it is rented for.
	MinUnits int64 `json:"min_units"`
	// The most periods it is rented for; null: no limit of its own, up to 90
	// days or nights, 52 weeks, 24 half months or 12 months.
	MaxUnits *int64 `json:"max_units"`
}

// RentalRateWritePrice is what one period of this rate costs, in the minor
// unit.
type RentalRateWritePrice struct {
	Amount int64 `json:"amount"`
	// Must be the workspace's currency.
	Currency string `json:"currency"`
}

type RentalRateWrite struct {
	// What one period of this rate is. Neither the rental's own `unit` nor
	// another rate's. One of: day, night, week, half_month, month.
	Unit string `json:"unit"`
	// What one period of this rate costs, in the minor unit.
	Price RentalRateWritePrice `json:"price"`
	// The fewest periods it is rented for. Left out, 1.
	MinUnits *int64 `json:"min_units,omitempty"`
	// The most periods it is rented for. Left out or null, no limit of its own:
	// up to 90 days or nights, 52 weeks, 24 half months or 12 months.
	MaxUnits Nullable[int64] `json:"max_units,omitempty"`
}

// RentalTerms is how a rental sold by dates works.
type RentalTerms struct {
	// What one period is, and what the price is for: a `day` (a bike, a car), a
	// `night` (a cabin), a `week`, a `half_month` of 15 days or a `month`, from
	// a date to the same one of the next month (a parking space). One of: day,
	// night, week, half_month, month.
	Unit string `json:"unit"`
	// When it is handed over on its first day, as `HH:MM` in the location's
	// time zone.
	StartTime string `json:"start_time"`
	// When it comes back, as `HH:MM`. No later than `start_time`, it ends on
	// the date its last period is complete: one night, the next day; one month
	// from the 5th, the 5th. Later than `start_time`, on the date before: one
	// day comes back the same day. By the night it is never later.
	EndTime string `json:"end_time"`
	// The fewest periods it is rented for.
	MinUnits int64 `json:"min_units"`
	// The most periods it is rented for; null: no limit of its own, up to 90
	// days or nights, 52 weeks, 24 half months or 12 months.
	MaxUnits *int64 `json:"max_units"`
	// Whether it only starts and ends while the location is open.
	WithinHours bool `json:"within_hours"`
	// The other periods it is sold by, each at its own price; empty when it is
	// sold only by its `unit`.
	OtherRates []RentalRate `json:"other_rates"`
}

type RentalTermsWrite struct {
	// What one period is, and what the price is for: a `day` (a bike, a car), a
	// `night` (a cabin), a `week`, a `half_month` of 15 days or a `month`, from
	// a date to the same one of the next month (a parking space). One of: day,
	// night, week, half_month, month.
	Unit string `json:"unit"`
	// When it is handed over on its first day, as `HH:MM` in the location's
	// time zone.
	StartTime string `json:"start_time"`
	// When it comes back, as `HH:MM`. No later than `start_time`, it ends on
	// the date its last period is complete: one night, the next day; one month
	// from the 5th, the 5th. Later than `start_time`, on the date before: one
	// day comes back the same day. By the night it is never later.
	EndTime string `json:"end_time"`
	// The fewest periods it is rented for. Left out, 1.
	MinUnits *int64 `json:"min_units,omitempty"`
	// The most periods it is rented for. Left out or null, no limit of its own:
	// up to 90 days or nights, 52 weeks, 24 half months or 12 months.
	MaxUnits Nullable[int64] `json:"max_units,omitempty"`
	// Whether it only starts and ends while the location is open. `false` for a
	// place that takes guests on a day its desk is closed. Left out, `true`.
	WithinHours *bool `json:"within_hours,omitempty"`
	// The other periods it is sold by, each at its own price: a bed by the
	// night that is also rented by the week and by the month. They share its
	// hours and its units. The list replaces the saved one, and an empty one
	// removes them. Left out, the saved ones stay, except one with the `unit`
	// you send as the rental's own.
	OtherRates *[]RentalRateWrite `json:"other_rates,omitempty"`
}

type ServiceCategory struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type ServiceScheduledPrice struct {
	Price Money `json:"price"`
	// The day it holds from, as `YYYY-MM-DD` in the location's time zone.
	EffectiveOn string `json:"effective_on"`
}

// ServicePrepayment is what the business asks ahead to hold a time of this
// service.
type ServicePrepayment struct {
	// What a booking must pay ahead: nothing, a deposit, or the full price. One
	// of: none, deposit, full.
	Requirement string `json:"requirement"`
	// The deposit at the service's price, when `requirement` is `deposit`.
	Deposit *Money `json:"deposit"`
}

// ServiceCancellation is the service's cancellation policy.
type ServiceCancellation struct {
	// How long before the start a customer may still cancel and get money back.
	// 0: no deadline.
	DeadlineMinutes int64 `json:"deadline_minutes"`
	// How much of what was paid goes back when they cancel in time, from 0 to
	// 100.
	RefundPercent int64 `json:"refund_percent"`
}

type ServiceResourcesItem struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// Service is something customers book a time for.
type Service struct {
	ID         string `json:"id"`
	Object     string `json:"object"`
	LocationID string `json:"location_id"`
	// Your own code for the service, when it has one. Unique in the location.
	// Use it to address the service as `ext:<external_id>`.
	ExternalID *string `json:"external_id"`
	// An appointment with the business, or something it rents out. One of:
	// appointment, rental.
	Kind string `json:"kind"`
	Name string `json:"name"`
	// Other names customers use for it; the WhatsApp assistant understands them
	// and its search finds it by them. Up to 8, 40 characters each.
	AlternateNames []string `json:"alternate_names"`
	// Where it is given: `business`, the customer comes; `customer`, the
	// business goes to the customer's address, which `createBooking` then asks
	// for in `visit`. One of: business, customer.
	Place string `json:"place"`
	// Whether customers can book it now: false once it is switched off or left
	// without a price. Lists return only bookable services; an event's data may
	// carry one that is not.
	Bookable    bool    `json:"bookable"`
	Description *string `json:"description"`
	// The service's photo, when it has one.
	ImageURL *string          `json:"image_url"`
	Category *ServiceCategory `json:"category"`
	// How long a booking of it lasts. 1440 for a rental by dates:
	// `rental_terms` says how it is sold.
	DurationMinutes *int64 `json:"duration_minutes"`
	// Set when it is rented by dates: it is booked by dates (`rental_starts` of
	// its availability, `stay_units` of a booking) and not by the hour. Null
	// for an appointment or a rental by the hour.
	RentalTerms *RentalTerms `json:"rental_terms"`
	// What it costs. With `rental_terms`, what one period of its `unit` costs;
	// the ones in `other_rates` have their own price.
	Price *Money `json:"price"`
	// The next list price the business scheduled, which a booking for that day
	// or later already pays. Null when none is scheduled.
	ScheduledPrice *ServiceScheduledPrice `json:"scheduled_price"`
	// What the business asks ahead to hold a time of this service.
	Prepayment ServicePrepayment `json:"prepayment"`
	// The ways a customer can pay ahead at this location: what `payment_method`
	// takes when creating a booking. Empty when the location takes no payment
	// ahead. One of: online, online_transfer, bank_transfer.
	PaymentMethods []string `json:"payment_methods"`
	// The service's cancellation policy.
	Cancellation ServiceCancellation `json:"cancellation"`
	// Whether a booking must say who attends it: send a `professional_id` when
	// creating one.
	RequiresProfessional bool `json:"requires_professional"`
	// Whether a booking takes one of the service's units. Send a `resource_id`
	// to choose it; left out, the first free one is given.
	RequiresResource bool `json:"requires_resource"`
	// The units of the service that can be booked (courts, rooms); empty when
	// it has none.
	Resources []ServiceResourcesItem `json:"resources"`
	// A moment in UTC, in ISO 8601.
	UpdatedAt string `json:"updated_at"`
}

type ServiceList struct {
	Object string    `json:"object"`
	Data   []Service `json:"data"`
	// Send it as `cursor` to read the next page. Null on the last page.
	NextCursor *string `json:"next_cursor"`
}

// PageData returns the items of the page.
func (p *ServiceList) PageData() []Service { return p.Data }

// PageNextCursor returns the cursor of the next page; nil on the last.
func (p *ServiceList) PageNextCursor() *string { return p.NextCursor }

// ServiceSync is what a sync changed.
type ServiceSync struct {
	Object string `json:"object"`
	// Services that did not exist.
	Created int64 `json:"created"`
	// Services that were changed.
	Updated int64 `json:"updated"`
	// Services left as they were; each result says why.
	Skipped int64 `json:"skipped"`
	// One per service sent, in the order they were sent.
	Results []ServiceSyncResult `json:"results"`
}

type ServiceSyncRequest struct {
	// From 1 to 50 services.
	Services []ServiceWrite `json:"services"`
}

type ServiceSyncResult struct {
	ExternalID string `json:"external_id"`
	// The service's id in Wonkka; null when it was skipped.
	ID *string `json:"id"`
	// One of: created, updated, skipped.
	Status string `json:"status"`
	// Why it was skipped. `name_duration_and_price_required`: the code is new
	// and a service cannot be created without the three (a rental by dates
	// needs no duration). `kind_cannot_change`: the `kind` sent is not the
	// service's own. `external_id_taken`: something else of the location's
	// catalog (a product, a class or a plan) already has that code. `rejected`:
	// the business's own rules refused it; `detail` says why. One of:
	// name_duration_and_price_required, kind_cannot_change, external_id_taken,
	// rejected.
	Reason *string `json:"reason"`
	// With `rejected`, why, in the workspace's language and as the panel says
	// it. With `created` or `updated`, set only when the service was saved but
	// could not be withdrawn or brought back: why `active` was left as it was.
	// Null otherwise.
	Detail *string `json:"detail"`
}

// ServiceWritePrice is the list price, in the minor unit. Required to create a
// service. With `rental_terms`, it is the price of one period of its `unit`;
// the ones in `other_rates` have their own.
type ServiceWritePrice struct {
	Amount int64 `json:"amount"`
	// Must be the workspace's currency.
	Currency string `json:"currency"`
}

// ServiceWritePrepaymentDeposit is the deposit, when `requirement` is
// `deposit`.
type ServiceWritePrepaymentDeposit struct {
	Amount int64 `json:"amount"`
	// Must be the workspace's currency.
	Currency string `json:"currency"`
}

// ServiceWritePrepayment is what the business asks ahead to hold a time of this
// service.
type ServiceWritePrepayment struct {
	// What a booking must pay ahead: nothing, a deposit, or the full price.
	// Asking for money ahead needs a way to collect it online. One of: none,
	// deposit, full.
	Requirement string `json:"requirement"`
	// The deposit, when `requirement` is `deposit`.
	Deposit *ServiceWritePrepaymentDeposit `json:"deposit,omitempty"`
}

type ServiceWrite struct {
	// Your own code for the service. It decides which service is updated; a new
	// code creates one.
	ExternalID string `json:"external_id"`
	// What a new service is: an appointment (the default) or something rented
	// out, which one sent with `rental_terms` always is. A service never
	// changes kind. One of: appointment, rental.
	Kind *string `json:"kind,omitempty"`
	// Required to create a service.
	Name *string `json:"name,omitempty"`
	// Other names customers use for it; the WhatsApp assistant understands them
	// and its search finds it by them. Up to 8, 40 characters each. The list
	// replaces the one stored, without repeats or the name itself; send it
	// empty to clear them. Left out, they stay as they are.
	AlternateNames *[]string `json:"alternate_names,omitempty"`
	Description    *string   `json:"description,omitempty"`
	// How long a booking of it lasts. Required to create a service. A rental by
	// dates (`rental_terms`) does not need it.
	DurationMinutes *int64 `json:"duration_minutes,omitempty"`
	// The list price, in the minor unit. Required to create a service. With
	// `rental_terms`, it is the price of one period of its `unit`; the ones in
	// `other_rates` have their own.
	Price *ServiceWritePrice `json:"price,omitempty"`
	// Set to rent it by dates instead of by the hour: a cabin, a car. The
	// object replaces the terms the rental had, except `other_rates`, which
	// stay when they are left out. `null` goes back to renting it by the hour
	// and needs `duration_minutes`. Left out, nothing changes. Bookings already
	// made stay as they are.
	RentalTerms Nullable[RentalTermsWrite] `json:"rental_terms,omitempty"`
	// `false` withdraws the service: it can no longer be booked, and its
	// history stays. `true` brings it back.
	Active *bool `json:"active,omitempty"`
	// Whether a booking must say who attends it. The location needs at least
	// one professional for it.
	RequiresProfessional *bool `json:"requires_professional,omitempty"`
	// What the business asks ahead to hold a time of this service.
	Prepayment *ServiceWritePrepayment `json:"prepayment,omitempty"`
}

// StockAdjustment is one change of a product's count, said by difference.
type StockAdjustment struct {
	ID         string `json:"id"`
	Object     string `json:"object"`
	ProductID  string `json:"product_id"`
	LocationID string `json:"location_id"`
	// Your own id for the adjustment, when you sent one.
	ExternalID *string `json:"external_id"`
	// Units that came in (positive) or went out (negative).
	Delta int64 `json:"delta"`
	// The product's count right after it.
	Stock int64 `json:"stock"`
	// One of: received, sold_elsewhere, damaged, correction, count.
	Reason string  `json:"reason"`
	Note   *string `json:"note"`
	// Who made it: an API key, or someone of the team from the panel. One of:
	// api, panel.
	Source string `json:"source"`
	// A moment in UTC, in ISO 8601.
	CreatedAt string `json:"created_at"`
}

type StockAdjustmentList struct {
	Object string            `json:"object"`
	Data   []StockAdjustment `json:"data"`
	// Send it as `cursor` to read the next page. Null on the last page.
	NextCursor *string `json:"next_cursor"`
}

// PageData returns the items of the page.
func (p *StockAdjustmentList) PageData() []StockAdjustment { return p.Data }

// PageNextCursor returns the cursor of the next page; nil on the last.
func (p *StockAdjustmentList) PageNextCursor() *string { return p.NextCursor }

type SurveyResponseCustomer struct {
	ID         string  `json:"id"`
	ExternalID *string `json:"external_id"`
	Name       *string `json:"name"`
	Phone      *string `json:"phone"`
}

type SurveyResponseAboutItemService struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type SurveyResponseAboutItemProfessional struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type SurveyResponseAboutItem struct {
	// One of: booking, rental, class, order.
	Type string `json:"type"`
	// The booking or rental it is about.
	BookingID *string `json:"booking_id"`
	// The class enrollment it is about.
	EnrollmentID *string `json:"enrollment_id"`
	// The order it is about.
	OrderID      *string                              `json:"order_id"`
	Service      *SurveyResponseAboutItemService      `json:"service"`
	Professional *SurveyResponseAboutItemProfessional `json:"professional"`
	// When the visit ended or the order was delivered.
	EndedAt string `json:"ended_at"`
}

// SurveyResponse is a customer's answer to a satisfaction survey.
type SurveyResponse struct {
	ID         string `json:"id"`
	Object     string `json:"object"`
	LocationID string `json:"location_id"`
	// `service` asks how a visit or an order went; `agent` asks whether
	// chatting with the assistant helped. One of: service, agent.
	Kind string `json:"kind"`
	// What the customer tapped: `great`, `good` or `poor` for a `service`
	// survey; `helpful` or `unhelpful` for an `agent` one. One of: great, good,
	// poor, helpful, unhelpful.
	Rating string `json:"rating"`
	// What they wrote after rating, when they did.
	Comment *string `json:"comment"`
	// What the question named, as the customer read it.
	Subject  *string                 `json:"subject"`
	Customer *SurveyResponseCustomer `json:"customer"`
	// What the survey asked about: one entry per visit or order it covered.
	// Empty for an `agent` survey.
	About []SurveyResponseAboutItem `json:"about"`
	// The conversation the customer answered in.
	ConversationID *string `json:"conversation_id"`
	// A moment in UTC, in ISO 8601.
	AskedAt string `json:"asked_at"`
	// A moment in UTC, in ISO 8601.
	RespondedAt string `json:"responded_at"`
}

type SurveyResponseList struct {
	Object string           `json:"object"`
	Data   []SurveyResponse `json:"data"`
	// Send it as `cursor` to read the next page. Null on the last page.
	NextCursor *string `json:"next_cursor"`
}

// PageData returns the items of the page.
func (p *SurveyResponseList) PageData() []SurveyResponse { return p.Data }

// PageNextCursor returns the cursor of the next page; nil on the last.
func (p *SurveyResponseList) PageNextCursor() *string { return p.NextCursor }

type TableAvailabilityTimesItem struct {
	// A moment in UTC, in ISO 8601.
	StartsAt string `json:"starts_at"`
	// The same, on the location's clock.
	Time string `json:"time"`
	// Whether a table for them is free and a customer may still reserve that
	// time.
	Available bool `json:"available"`
}

// TableAvailability is when a group gets a table on a day.
type TableAvailability struct {
	Object     string `json:"object"`
	LocationID string `json:"location_id"`
	// The day, as `YYYY-MM-DD` in the location's time zone.
	Date   string `json:"date"`
	Guests int64  `json:"guests"`
	// The time zone the location keeps its hours in.
	Timezone string `json:"timezone"`
	// The day's times. Empty when the location is closed.
	Times []TableAvailabilityTimesItem `json:"times"`
}

type TableBillTable struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type TableBillWaitersItem struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type TableBillOrdersItem struct {
	ID        string `json:"id"`
	Reference string `json:"reference"`
	Total     Money  `json:"total"`
	Balance   Money  `json:"balance"`
}

type TableBillCall struct {
	// A moment in UTC, in ISO 8601.
	RequestedAt string `json:"requested_at"`
	Reason      string `json:"reason"`
}

// TableBill is what the people at a table owe, from when they sit until they
// leave.
type TableBill struct {
	ID         string `json:"id"`
	Object     string `json:"object"`
	LocationID string `json:"location_id"`
	// `open` while people are at the table; `closed` once it was freed. One of:
	// open, closed.
	Status string `json:"status"`
	// Where they sit. Null for a bill at no table, as one kept at the bar.
	Table *TableBillTable `json:"table"`
	// Who it is for, when it was opened at no table. It stays once they sit
	// down.
	Name *string `json:"name"`
	// People at the table. Null until someone says.
	Guests *int64 `json:"guests"`
	// Of them, those who pay no cover charge, such as children.
	ExemptGuests int64 `json:"exempt_guests"`
	// Who serves it, the first one first.
	Waiters []TableBillWaitersItem `json:"waiters"`
	// The orders on it, oldest first, without the cancelled ones. Read one's
	// items with `GET /orders/{id}`.
	Orders []TableBillOrdersItem `json:"orders"`
	// The discount code all its orders are priced with.
	DiscountCode *string `json:"discount_code"`
	// What its orders add up to, cover charge included.
	Total Money `json:"total"`
	// What was collected of it, less what was given back.
	Paid Money `json:"paid"`
	// What is still owed.
	Balance Money `json:"balance"`
	// What was left as a tip. It is never part of `total`.
	Tips Money `json:"tips"`
	// They asked for someone at the table, and for what. Null once attended.
	Call *TableBillCall `json:"call"`
	// When they asked for the bill.
	BillRequestedAt *string `json:"bill_requested_at"`
	// A moment in UTC, in ISO 8601.
	OpenedAt string  `json:"opened_at"`
	ClosedAt *string `json:"closed_at"`
	// A moment in UTC, in ISO 8601.
	CreatedAt string `json:"created_at"`
	// When the bill itself last changed. Its orders and their payments keep
	// their own.
	UpdatedAt string `json:"updated_at"`
}

type TableBillCreate struct {
	// The table, from `GET /tables`. Leave it out and send `name` for a bill at
	// no table.
	TableID *string `json:"table_id,omitempty"`
	// Who a bill at no table is for, as one kept at the bar. It has at least
	// one letter. `moveTableBill` takes it to a table once they sit down.
	Name *string `json:"name,omitempty"`
	// People at the table, whom the cover charge counts.
	Guests *int64 `json:"guests,omitempty"`
	// Of them, those who pay no cover charge.
	ExemptGuests *int64 `json:"exempt_guests,omitempty"`
	// Who serves it, from `waiters` of `GET /dining-settings`.
	WaiterIDs *[]string `json:"waiter_ids,omitempty"`
}

type TableBillList struct {
	Object string      `json:"object"`
	Data   []TableBill `json:"data"`
	// Send it as `cursor` to read the next page. Null on the last page.
	NextCursor *string `json:"next_cursor"`
}

// PageData returns the items of the page.
func (p *TableBillList) PageData() []TableBill { return p.Data }

// PageNextCursor returns the cursor of the next page; nil on the last.
func (p *TableBillList) PageNextCursor() *string { return p.NextCursor }

type TableBillMove struct {
	// Where they sit now. A table with an open bill of its own joins it.
	TableID string `json:"table_id"`
}

type TableBillOrderItemsItemAnswersItem struct {
	// The `id` of an answer of one of the product's `options`.
	AnswerID string `json:"answer_id"`
	// How many units of the line take it. Left out, all of them.
	Quantity *int64 `json:"quantity,omitempty"`
}

type TableBillOrderItemsItem struct {
	// The product's `id`, or `ext:` followed by your `external_id`.
	ProductID string  `json:"product_id"`
	Quantity  int64   `json:"quantity"`
	Notes     *string `json:"notes,omitempty"`
	// The answers to the product's `options`. An option left unanswered takes
	// its default; a required one without a default must be answered.
	Answers *[]TableBillOrderItemsItemAnswersItem `json:"answers,omitempty"`
}

type TableBillOrder struct {
	// Your own id for the order. Sending the same one again places nothing new
	// and answers with the order already placed, so a retry is safe.
	ExternalID *string `json:"external_id,omitempty"`
	// Who orders: the customer's `id`, or `ext:` followed by your
	// `external_id`. Left out, nobody in particular.
	CustomerID *string                   `json:"customer_id,omitempty"`
	Items      []TableBillOrderItemsItem `json:"items"`
	// For the kitchen, about the whole order.
	Notes *string `json:"notes,omitempty"`
}

// TableBillPaymentAmount is what was collected, without the tip. Left out, it
// is everything the bill still owes. It pays the oldest orders first.
type TableBillPaymentAmount struct {
	Amount   int64  `json:"amount"`
	Currency string `json:"currency"`
}

type TableBillPaymentTipAmount struct {
	Amount   int64  `json:"amount"`
	Currency string `json:"currency"`
}

// TableBillPaymentTip is what they left on top, kept apart from the sale.
type TableBillPaymentTip struct {
	Amount TableBillPaymentTipAmount `json:"amount"`
	// How the tip was left. Left out, like the payment. One of: cash,
	// bank_transfer, card, other.
	Method *string `json:"method,omitempty"`
	// Whose it is, shared in equal parts. Left out, of who serves the table;
	// with nobody serving, the whole team's.
	WaiterIDs *[]string `json:"waiter_ids,omitempty"`
}

type TableBillPayment struct {
	// How it was paid. One of: cash, bank_transfer, card, other.
	Method string `json:"method"`
	// What was collected, without the tip. Left out, it is everything the bill
	// still owes. It pays the oldest orders first.
	Amount *TableBillPaymentAmount `json:"amount,omitempty"`
	// What they left on top, kept apart from the sale.
	Tip *TableBillPaymentTip `json:"tip,omitempty"`
	// `true` frees the table once nothing is owed. Left out, it stays open.
	Close *bool `json:"close,omitempty"`
	// Your id for the payment. Sending the same one again records nothing new,
	// so a retry is safe.
	ExternalID *string `json:"external_id,omitempty"`
	Note       *string `json:"note,omitempty"`
}

type TableBillUpdate struct {
	// People at the table now. Their cover charges are added to the bill or
	// taken off it.
	Guests *int64 `json:"guests,omitempty"`
	// Of them, those who pay no cover charge.
	ExemptGuests *int64 `json:"exempt_guests,omitempty"`
	// Who serves it from now on, all of them.
	WaiterIDs *[]string `json:"waiter_ids,omitempty"`
	// `true` tells the team the table asked for the bill; `false` that somebody
	// took it.
	BillRequested *bool `json:"bill_requested,omitempty"`
	// Somebody went to the table that was calling.
	CallAnswered *bool `json:"call_answered,omitempty"`
}

type TableReservationCustomer struct {
	ID         string  `json:"id"`
	ExternalID *string `json:"external_id"`
	Name       *string `json:"name"`
	Phone      *string `json:"phone"`
}

type TableReservationTable struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type TableReservationArea struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type TableReservationDeposit struct {
	Total Money `json:"total"`
	// What the business collected and still keeps, online or by hand:
	// everything collected less `refunded`.
	Paid Money `json:"paid"`
	// What was given back to the customer, of what they had paid.
	Refunded Money `json:"refunded"`
	// What is still owed: `total` less everything collected, which is `paid`
	// plus `refunded`, and never below 0. A refund does not reopen the debt:
	// paid in full and then refunded in full, it reads `paid` 0, `refunded` the
	// total and `balance` 0.
	Balance Money `json:"balance"`
}

// TableReservation is a table kept for a customer.
type TableReservation struct {
	ID     string `json:"id"`
	Object string `json:"object"`
	// Its number, as the business and the customer read it.
	Reference string `json:"reference"`
	// Your own id for it, when your system made it. Use it to address the
	// reservation as `ext:<external_id>`.
	ExternalID *string `json:"external_id"`
	LocationID string  `json:"location_id"`
	// `awaiting_deposit` waits for the customer to pay to keep the table, until
	// `expires_at`; `confirmed` keeps it; `seated` arrived; `no_show` did not
	// come; `canceled` will not happen. One of: awaiting_deposit, confirmed,
	// seated, no_show, canceled.
	Status   string                   `json:"status"`
	Customer TableReservationCustomer `json:"customer"`
	Guests   int64                    `json:"guests"`
	// A moment in UTC, in ISO 8601.
	StartsAt string `json:"starts_at"`
	// Until when the table is kept for them.
	EndsAt string `json:"ends_at"`
	// The table the team gave them. Null: any that is free when they come.
	Table *TableReservationTable `json:"table"`
	// The part of the room they asked for. Null: any.
	Area  *TableReservationArea `json:"area"`
	Notes *string               `json:"notes"`
	// What they pay to keep the table, taken off their bill. Null when nothing
	// was asked.
	Deposit *TableReservationDeposit `json:"deposit"`
	// The table bill opened when they sat down.
	BillID *string `json:"bill_id"`
	// Where it came from: WhatsApp, the panel (`dashboard`) or this API,
	// mostly. One of: whatsapp, dashboard, counter, import, api, system.
	Source string `json:"source"`
	// Until when the deposit can be paid.
	ExpiresAt  *string `json:"expires_at"`
	SeatedAt   *string `json:"seated_at"`
	NoShowAt   *string `json:"no_show_at"`
	CanceledAt *string `json:"canceled_at"`
	// A moment in UTC, in ISO 8601.
	CreatedAt string `json:"created_at"`
	// A moment in UTC, in ISO 8601.
	UpdatedAt string `json:"updated_at"`
}

type TableReservationCancel struct {
	// Whether the customer is told on WhatsApp. Left out, they are.
	NotifyCustomer *bool `json:"notify_customer,omitempty"`
}

type TableReservationCreate struct {
	// Your own id for the reservation. Sending the same one again makes nothing
	// new and answers with the one already made, so a retry is safe.
	ExternalID *string `json:"external_id,omitempty"`
	// Who it is for: the customer's `id`, or `ext:` followed by your
	// `external_id`. Create the customer first with `PUT /customers/{id}`.
	CustomerID string `json:"customer_id"`
	// When they come, in ISO 8601: one of the times of `GET
	// /table-availability`.
	StartsAt string `json:"starts_at"`
	Guests   int64  `json:"guests"`
	// A table for them, from `GET /tables`. Left out, any that is free when
	// they come.
	TableID *string `json:"table_id,omitempty"`
	// The part of the room they asked for, from `areas` of `GET
	// /dining-settings`. Left out, any.
	AreaID *string `json:"area_id,omitempty"`
	// What they asked for.
	Notes *string `json:"notes,omitempty"`
	// Whether the customer is told on WhatsApp. Left out, they are.
	NotifyCustomer *bool `json:"notify_customer,omitempty"`
	// For a system the team operates: `true` reserves as the team can, over a
	// full room, outside the hours and past what customers may reserve on their
	// own. Left out, `false`.
	OverrideRules *bool `json:"override_rules,omitempty"`
}

type TableReservationList struct {
	Object string             `json:"object"`
	Data   []TableReservation `json:"data"`
	// Send it as `cursor` to read the next page. Null on the last page.
	NextCursor *string `json:"next_cursor"`
}

// PageData returns the items of the page.
func (p *TableReservationList) PageData() []TableReservation { return p.Data }

// PageNextCursor returns the cursor of the next page; nil on the last.
func (p *TableReservationList) PageNextCursor() *string { return p.NextCursor }

type TableReservationSeat struct {
	// The table they sit at.
	TableID string `json:"table_id"`
	// `true` sits them at a table that is taken, on its bill. Left out, a taken
	// table is refused.
	Join *bool `json:"join,omitempty"`
}

type TableReservationUpdate struct {
	// When they come now, in ISO 8601.
	StartsAt *string `json:"starts_at,omitempty"`
	Guests   *int64  `json:"guests,omitempty"`
	// Another table for them; `null` leaves it for when they come.
	TableID Nullable[string] `json:"table_id,omitempty"`
	// Another part of the room; `null` is any.
	AreaID Nullable[string] `json:"area_id,omitempty"`
	// What they asked for; `null` clears it.
	Notes Nullable[string] `json:"notes,omitempty"`
	// Whether a customer whose time changed is told on WhatsApp. Left out, they
	// are.
	NotifyCustomer *bool `json:"notify_customer,omitempty"`
	// For a system the team operates: `true` reserves as the team can, over a
	// full room, outside the hours and past what customers may reserve on their
	// own. Left out, `false`.
	OverrideRules *bool `json:"override_rules,omitempty"`
}

// WebhookDeliveryEvent is the event it carries. Read it whole from the events
// feed by its `id`.
type WebhookDeliveryEvent struct {
	ID   string `json:"id"`
	Type string `json:"type"`
}

// WebhookDelivery is one event on its way to one of your endpoints.
type WebhookDelivery struct {
	ID     string `json:"id"`
	Object string `json:"object"`
	// The event it carries. Read it whole from the events feed by its `id`.
	Event WebhookDeliveryEvent `json:"event"`
	// `delivered` once your endpoint answered with a 2xx; `pending` while it
	// waits for its first try or for the next one after a failure; `failed`
	// when every try failed and Wonkka gave up. One of: pending, delivered,
	// failed.
	Status string `json:"status"`
	// How many times it was sent, the ones you asked for included. Wonkka tries
	// at once and then, while the endpoint does not answer 2xx, after 1, 5 and
	// 30 minutes and 2, 6 and 24 hours; a try you ask for uses none of those
	// up.
	Attempts int64 `json:"attempts"`
	// The HTTP status your endpoint answered the last try with. Null before the
	// first try and when it could not be reached.
	ResponseStatus *int64 `json:"response_status"`
	// Why the last try failed: `timeout` (no answer in 10 seconds),
	// `unreachable`, `http_<status>`, `endpoint_disabled` or `event_gone`
	// (there was nothing left to send). Null when it has not failed.
	Error *string `json:"error"`
	// When it is tried next. Null once it was delivered or given up.
	NextAttemptAt *string `json:"next_attempt_at"`
	DeliveredAt   *string `json:"delivered_at"`
	// A moment in UTC, in ISO 8601.
	CreatedAt string `json:"created_at"`
}

type WebhookDeliveryList struct {
	Object string            `json:"object"`
	Data   []WebhookDelivery `json:"data"`
	// Send it as `cursor` to read the next page. Null on the last page.
	NextCursor *string `json:"next_cursor"`
}

// PageData returns the items of the page.
func (p *WebhookDeliveryList) PageData() []WebhookDelivery { return p.Data }

// PageNextCursor returns the cursor of the next page; nil on the last.
func (p *WebhookDeliveryList) PageNextCursor() *string { return p.NextCursor }

// WebhookEndpoint is a URL of yours that Wonkka sends the workspace's events
// to. An endpoint made through the API is switched off when the key or
// connection that made it is revoked.
type WebhookEndpoint struct {
	ID     string `json:"id"`
	Object string `json:"object"`
	Name   string `json:"name"`
	URL    string `json:"url"`
	// The event types it hears about. Empty, for an endpoint made in the panel,
	// is every event except `message.received` and `record.completed`. One of:
	// order.created, order.updated, order.overdue, order_intake.updated,
	// product.created, product.updated, product.deleted, product.stock_changed,
	// table_bill.opened, table_bill.updated, table_bill.closed,
	// table_reservation.created, table_reservation.updated, booking.created,
	// booking.updated, class_session.created, class_session.updated,
	// enrollment.created, enrollment.updated, enrollment.waitlist_offered,
	// membership.created, membership.updated, membership.payment_due,
	// membership.payment_paid, membership.expired,
	// membership.plan_change_requested, membership.renewal_requested,
	// check_in.created, work_order.created, work_order.updated, asset.created,
	// asset.updated, service.created, service.updated, professional.created,
	// professional.updated, block.created, block.deleted, customer.created,
	// customer.updated, record.completed, conversation.handoff_requested,
	// conversation.resolved, message.received, survey.responded,
	// payment.created, payment.paid, payment.failed, payment.expired,
	// payment.canceled, payment.refunded, payment.review_required,
	// payment.disputed, invoice.issued, credit_note.issued.
	Events []string `json:"events"`
	// The location it is held to when a key held to one location made it: it
	// then hears only that location's events and workspace-level ones. Null:
	// every location.
	LocationID *string `json:"location_id"`
	// `active` receives events; `failing` did not answer the last ones and is
	// still tried; `disabled` receives nothing, switched off by you or after
	// failing for days. One of: active, failing, disabled.
	Status          string  `json:"status"`
	LastDeliveredAt *string `json:"last_delivered_at"`
	FailingSince    *string `json:"failing_since"`
	// A moment in UTC, in ISO 8601.
	CreatedAt string `json:"created_at"`
}

type WebhookEndpointCreate struct {
	// What you call it.
	Name string `json:"name"`
	// A public `https` address of yours.
	URL string `json:"url"`
	// The event types it hears about. The key must be able to read each one: an
	// event needs the read scope of what it is about, and naming one the key
	// cannot read answers `auth.insufficient_scope`. Empty is every event the
	// key may read, written out in the answer's `events`, except
	// `message.received` and `record.completed`, which have to be named. One
	// of: order.created, order.updated, order.overdue, order_intake.updated,
	// product.created, product.updated, product.deleted, product.stock_changed,
	// table_bill.opened, table_bill.updated, table_bill.closed,
	// table_reservation.created, table_reservation.updated, booking.created,
	// booking.updated, class_session.created, class_session.updated,
	// enrollment.created, enrollment.updated, enrollment.waitlist_offered,
	// membership.created, membership.updated, membership.payment_due,
	// membership.payment_paid, membership.expired,
	// membership.plan_change_requested, membership.renewal_requested,
	// check_in.created, work_order.created, work_order.updated, asset.created,
	// asset.updated, service.created, service.updated, professional.created,
	// professional.updated, block.created, block.deleted, customer.created,
	// customer.updated, record.completed, conversation.handoff_requested,
	// conversation.resolved, message.received, survey.responded,
	// payment.created, payment.paid, payment.failed, payment.expired,
	// payment.canceled, payment.refunded, payment.review_required,
	// payment.disputed, invoice.issued, credit_note.issued.
	Events *[]string `json:"events,omitempty"`
}

// WebhookEndpointCreated is a new webhook endpoint, with its signing secret.
type WebhookEndpointCreated struct {
	ID     string `json:"id"`
	Object string `json:"object"`
	Name   string `json:"name"`
	URL    string `json:"url"`
	// The event types it hears about. Empty, for an endpoint made in the panel,
	// is every event except `message.received` and `record.completed`. One of:
	// order.created, order.updated, order.overdue, order_intake.updated,
	// product.created, product.updated, product.deleted, product.stock_changed,
	// table_bill.opened, table_bill.updated, table_bill.closed,
	// table_reservation.created, table_reservation.updated, booking.created,
	// booking.updated, class_session.created, class_session.updated,
	// enrollment.created, enrollment.updated, enrollment.waitlist_offered,
	// membership.created, membership.updated, membership.payment_due,
	// membership.payment_paid, membership.expired,
	// membership.plan_change_requested, membership.renewal_requested,
	// check_in.created, work_order.created, work_order.updated, asset.created,
	// asset.updated, service.created, service.updated, professional.created,
	// professional.updated, block.created, block.deleted, customer.created,
	// customer.updated, record.completed, conversation.handoff_requested,
	// conversation.resolved, message.received, survey.responded,
	// payment.created, payment.paid, payment.failed, payment.expired,
	// payment.canceled, payment.refunded, payment.review_required,
	// payment.disputed, invoice.issued, credit_note.issued.
	Events []string `json:"events"`
	// The location it is held to when a key held to one location made it: it
	// then hears only that location's events and workspace-level ones. Null:
	// every location.
	LocationID *string `json:"location_id"`
	// `active` receives events; `failing` did not answer the last ones and is
	// still tried; `disabled` receives nothing, switched off by you or after
	// failing for days. One of: active, failing, disabled.
	Status          string  `json:"status"`
	LastDeliveredAt *string `json:"last_delivered_at"`
	FailingSince    *string `json:"failing_since"`
	// A moment in UTC, in ISO 8601.
	CreatedAt string `json:"created_at"`
	// What signs every event sent to the endpoint. It is shown this once: keep
	// it to check each signature.
	Secret string `json:"secret"`
}

type WebhookEndpointDeleted struct {
	ID      string `json:"id"`
	Object  string `json:"object"`
	Deleted bool   `json:"deleted"`
}

type WebhookEndpointList struct {
	Object string            `json:"object"`
	Data   []WebhookEndpoint `json:"data"`
	// Send it as `cursor` to read the next page. Null on the last page.
	NextCursor *string `json:"next_cursor"`
}

// PageData returns the items of the page.
func (p *WebhookEndpointList) PageData() []WebhookEndpoint { return p.Data }

// PageNextCursor returns the cursor of the next page; nil on the last.
func (p *WebhookEndpointList) PageNextCursor() *string { return p.NextCursor }

type WebhookEndpointUpdate struct {
	// `false` switches it off; `true` switches it back on with a clean record.
	Enabled *bool `json:"enabled,omitempty"`
	// The event types it hears about. The key must be able to read each one: an
	// event needs the read scope of what it is about, and naming one the key
	// cannot read answers `auth.insufficient_scope`. Empty is every event the
	// key may read, written out in the answer's `events`, except
	// `message.received` and `record.completed`, which have to be named. One
	// of: order.created, order.updated, order.overdue, order_intake.updated,
	// product.created, product.updated, product.deleted, product.stock_changed,
	// table_bill.opened, table_bill.updated, table_bill.closed,
	// table_reservation.created, table_reservation.updated, booking.created,
	// booking.updated, class_session.created, class_session.updated,
	// enrollment.created, enrollment.updated, enrollment.waitlist_offered,
	// membership.created, membership.updated, membership.payment_due,
	// membership.payment_paid, membership.expired,
	// membership.plan_change_requested, membership.renewal_requested,
	// check_in.created, work_order.created, work_order.updated, asset.created,
	// asset.updated, service.created, service.updated, professional.created,
	// professional.updated, block.created, block.deleted, customer.created,
	// customer.updated, record.completed, conversation.handoff_requested,
	// conversation.resolved, message.received, survey.responded,
	// payment.created, payment.paid, payment.failed, payment.expired,
	// payment.canceled, payment.refunded, payment.review_required,
	// payment.disputed, invoice.issued, credit_note.issued.
	Events *[]string `json:"events,omitempty"`
}

// WebhookTest is how an endpoint answered a test event.
type WebhookTest struct {
	Object string `json:"object"`
	// Whether your endpoint answered with a 2xx.
	Delivered bool `json:"delivered"`
	// The HTTP status your endpoint answered. Null when it could not be reached
	// in time.
	Status *int64 `json:"status"`
}

// WorkOrderStage is the board column it is in.
type WorkOrderStage struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	// One of: requested, received, diagnosis, quote, in_progress, waiting,
	// ready, delivered, canceled.
	Kind string `json:"kind"`
}

type WorkOrderCustomer struct {
	ID         string  `json:"id"`
	ExternalID *string `json:"external_id"`
	Name       *string `json:"name"`
	Phone      *string `json:"phone"`
}

type WorkOrderAsset struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Kind  string `json:"kind"`
}

// WorkOrderQuote is where its quote stands.
type WorkOrderQuote struct {
	// `draft` before a quote is sent; then `sent`, `partial` while some items
	// wait for an answer, and `answered`. One of: draft, sent, partial,
	// answered.
	Status string `json:"status"`
	// How many quotes were sent. 0 before the first.
	Revision   int64   `json:"revision"`
	SentAt     *string `json:"sent_at"`
	AnsweredAt *string `json:"answered_at"`
}

// WorkOrderTotals is its money. It is collected and invoiced like an order: its
// payments name it in `pays`.
type WorkOrderTotals struct {
	// What the customer approved: what is charged.
	Approved Money `json:"approved"`
	Pending  Money `json:"pending"`
	Declined Money `json:"declined"`
	Paid     Money `json:"paid"`
	// What is left to pay of `approved`.
	Balance Money `json:"balance"`
}

// WorkOrder is what the business does to a customer's asset, from drop-off to
// pick-up: its stage on the board, its parts and labour, the customer's answers
// to its quote and what is paid.
type WorkOrder struct {
	ID         string `json:"id"`
	Object     string `json:"object"`
	Reference  string `json:"reference"`
	LocationID string `json:"location_id"`
	// `open` until it enters a `delivered` or `canceled` stage. One of: open,
	// delivered, canceled.
	Status string `json:"status"`
	// The board column it is in.
	Stage WorkOrderStage `json:"stage"`
	// Goes up by one on every stage move. Send it to `POST
	// /work-orders/{id}/move` so a move never overwrites a newer one.
	Revision int64             `json:"revision"`
	Customer WorkOrderCustomer `json:"customer"`
	Asset    WorkOrderAsset    `json:"asset"`
	// The booking it came with: the drop-off, or the visit to the customer.
	BookingID *string `json:"booking_id"`
	// The asset's reading at this visit.
	Reading *int64 `json:"reading"`
	// What the customer said is wrong.
	Problem   *string `json:"problem"`
	Diagnosis *string `json:"diagnosis"`
	// When the business promised it would be ready.
	PromisedAt *string `json:"promised_at"`
	// Where its quote stands.
	Quote WorkOrderQuote  `json:"quote"`
	Items []WorkOrderItem `json:"items"`
	// Its money. It is collected and invoiced like an order: its payments name
	// it in `pays`.
	Totals      WorkOrderTotals `json:"totals"`
	OperationID string          `json:"operation_id"`
	// A moment in UTC, in ISO 8601.
	CreatedAt string `json:"created_at"`
	// A moment in UTC, in ISO 8601.
	UpdatedAt string `json:"updated_at"`
	// A moment in UTC, in ISO 8601.
	StageChangedAt string  `json:"stage_changed_at"`
	DeliveredAt    *string `json:"delivered_at"`
	CanceledAt     *string `json:"canceled_at"`
}

// WorkOrderCreateAsset is an asset the customer brings for the first time: it
// is created with the work order.
type WorkOrderCreateAsset struct {
	KindID string `json:"kind_id"`
	// Its values, by the `id` of each field of its kind. Fields the kind does
	// not have are left out.
	Values any              `json:"values"`
	Notes  Nullable[string] `json:"notes,omitempty"`
}

// WorkOrderCreate is send `asset_id` or `asset`, one of them.
type WorkOrderCreate struct {
	// The location it is for. Required only when the workspace has several
	// locations and the API key is not limited to one.
	LocationID *string `json:"location_id,omitempty"`
	// Who brought it: the customer's `id`, or `ext:` followed by your
	// `external_id`.
	CustomerID string `json:"customer_id"`
	// One of the customer's assets. Send it or `asset`.
	AssetID *string `json:"asset_id,omitempty"`
	// An asset the customer brings for the first time: it is created with the
	// work order.
	Asset      *WorkOrderCreateAsset `json:"asset,omitempty"`
	Problem    Nullable[string]      `json:"problem,omitempty"`
	Reading    Nullable[int64]       `json:"reading,omitempty"`
	PromisedAt Nullable[string]      `json:"promised_at,omitempty"`
	// The drop-off booking it comes from.
	BookingID Nullable[string] `json:"booking_id,omitempty"`
}

// WorkOrderDecisions is the customer's answers the team heard another way (in
// person, on a call), by item `id`.
type WorkOrderDecisions struct {
	Approve *[]string `json:"approve,omitempty"`
	Decline *[]string `json:"decline,omitempty"`
	// Items to ask about again.
	Pending *[]string `json:"pending,omitempty"`
}

// WorkOrderItem is a part or labour line.
type WorkOrderItem struct {
	ID string `json:"id"`
	// A `part` is a product; `labour` is a service. One of: part, labour.
	Kind string `json:"kind"`
	// The product or service of the catalog it is, when it is one. A part that
	// counts stock leaves it when the work order is delivered.
	ProductID *string `json:"product_id"`
	Name      string  `json:"name"`
	Quantity  int64   `json:"quantity"`
	UnitPrice Money   `json:"unit_price"`
	Total     Money   `json:"total"`
	// The customer's answer. Only `approved` items are charged; one changed
	// after its quote went out is `pending` again. One of: pending, approved,
	// declined.
	Decision string `json:"decision"`
	// Who answered: the customer on WhatsApp, or the team for them. One of:
	// customer, team.
	DecidedBy *string `json:"decided_by"`
	DecidedAt *string `json:"decided_at"`
	// The quote it was sent in. Null until it is.
	QuoteRevision *int64 `json:"quote_revision"`
}

type WorkOrderItemCreate struct {
	// One of: part, labour.
	Kind string `json:"kind"`
	// The product (a part) or service (labour) of the catalog. Left out or
	// null: a line written freely.
	ProductID Nullable[string] `json:"product_id,omitempty"`
	Name      string           `json:"name"`
	Quantity  int64            `json:"quantity"`
	// In the currency's minor unit.
	UnitPrice int64 `json:"unit_price"`
}

type WorkOrderItemDelete struct {
	ItemID string `json:"item_id"`
}

// WorkOrderItemUpdate is the whole line as it should be. Changing its name,
// quantity or price after its quote went out makes it `pending` again.
type WorkOrderItemUpdate struct {
	ItemID string `json:"item_id"`
	// One of: part, labour.
	Kind string `json:"kind"`
	// The product (a part) or service (labour) of the catalog. Left out or
	// null: a line written freely.
	ProductID Nullable[string] `json:"product_id,omitempty"`
	Name      string           `json:"name"`
	Quantity  int64            `json:"quantity"`
	// In the currency's minor unit.
	UnitPrice int64 `json:"unit_price"`
}

type WorkOrderList struct {
	Object string      `json:"object"`
	Data   []WorkOrder `json:"data"`
	// Send it as `cursor` to read the next page. Null on the last page.
	NextCursor *string `json:"next_cursor"`
}

// PageData returns the items of the page.
func (p *WorkOrderList) PageData() []WorkOrder { return p.Data }

// PageNextCursor returns the cursor of the next page; nil on the last.
func (p *WorkOrderList) PageNextCursor() *string { return p.NextCursor }

type WorkOrderMove struct {
	StageID string `json:"stage_id"`
	// The `revision` you read. When the work order moved since, nothing changes
	// and the answer is `work_order.stale`. Left out: it moves whatever
	// happened before.
	Revision *int64 `json:"revision,omitempty"`
	// `false` keeps the customer from being told, even when the stage notifies.
	NotifyCustomer *bool `json:"notify_customer,omitempty"`
}

// WorkOrderPaymentAmount is what was collected. Left out, it is everything the
// work order still owes.
type WorkOrderPaymentAmount struct {
	Amount   int64  `json:"amount"`
	Currency string `json:"currency"`
}

type WorkOrderPayment struct {
	// How the customer paid. One of: cash, bank_transfer, card, other.
	Method string `json:"method"`
	// What was collected. Left out, it is everything the work order still owes.
	Amount *WorkOrderPaymentAmount `json:"amount,omitempty"`
	// Your id for the payment. Sending the same one again records nothing new,
	// so a retry is safe.
	ExternalID *string `json:"external_id,omitempty"`
	Note       *string `json:"note,omitempty"`
	// Whether the customer gets the receipt on WhatsApp. Left out, the
	// business's own rule decides.
	NotifyCustomer *bool `json:"notify_customer,omitempty"`
}

type WorkOrderStageList struct {
	Object string           `json:"object"`
	Data   []WorkOrderStage `json:"data"`
	// Send it as `cursor` to read the next page. Null on the last page.
	NextCursor *string `json:"next_cursor"`
}

// PageData returns the items of the page.
func (p *WorkOrderStageList) PageData() []WorkOrderStage { return p.Data }

// PageNextCursor returns the cursor of the next page; nil on the last.
func (p *WorkOrderStageList) PageNextCursor() *string { return p.NextCursor }

// WorkOrderUpdate is a field left out keeps its value and `null` clears it.
type WorkOrderUpdate struct {
	Problem    Nullable[string] `json:"problem,omitempty"`
	Diagnosis  Nullable[string] `json:"diagnosis,omitempty"`
	Reading    Nullable[int64]  `json:"reading,omitempty"`
	PromisedAt Nullable[string] `json:"promised_at,omitempty"`
}

type DeleteProductBody struct {
}

type CancelGiftCardBody struct {
}

type CancelRecordRequestBody struct {
}

type HoldConversationBody struct {
}

type ReleaseConversationBody struct {
}

type ResolveConversationBody struct {
}

type DeleteBlockBody struct {
}

type DeleteHoursChangeBody struct {
}

type ResumeMembershipBody struct {
}

type CancelPaymentRequestBody struct {
}

type CancelLiveChargeBody struct {
}

type CloseTableBillBody struct {
}

type MarkTableReservationNoShowBody struct {
}

type SendWorkOrderQuoteBody struct {
}

type DeleteWebhookEndpointBody struct {
}

type SendTestWebhookBody struct {
}

type RetryWebhookDeliveryBody struct {
}
