package rest

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"food-recipe/internal/domain"
	"food-recipe/internal/transport/rest/apierror"

	"github.com/gin-gonic/gin"
)

func render(err error, opts ...ErrorOption) (int, string) {
	gin.SetMode(gin.TestMode)
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = httptest.NewRequest("GET", "/", nil)
	respondError(c, err, opts...)
	var code string
	if i := indexOf(rec.Body.String(), `"code":"`); i >= 0 {
		rest := rec.Body.String()[i+8:]
		code = rest[:indexOf(rest, `"`)]
	}
	return rec.Code, code
}

func indexOf(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}

func TestEveryDomainErrorHasAMapping(t *testing.T) {
	cases := map[error]struct {
		status int
		code   string
	}{
		domain.ErrInvalidInput:        {400, apierror.InvalidInput},
		domain.ErrInvalidImage:        {400, apierror.InvalidImage},
		domain.ErrInvalidCredentials:  {401, apierror.InvalidCredentials},
		domain.ErrInvalidRefreshToken: {401, apierror.InvalidRefreshToken},
		domain.ErrInvalidResetToken:   {400, apierror.InvalidResetToken},
		domain.ErrUserNotFound:        {401, apierror.Unauthorized},
		domain.ErrEmailTaken:          {409, apierror.EmailTaken},
		domain.ErrForbidden:           {403, apierror.Forbidden},
		domain.ErrNotFound:            {404, apierror.NotFound},
		domain.ErrNotForSale:          {400, apierror.NotForSale},
		domain.ErrOwnRecipe:           {400, apierror.OwnRecipe},
		domain.ErrAlreadyPurchased:    {409, apierror.AlreadyPurchased},
		domain.ErrAmountMismatch:      {502, apierror.PaymentMismatch},
	}
	for err, want := range cases {
		// Mapped even when wrapped by a service.
		status, code := render(fmt.Errorf("doing a thing: %w", err))
		if status != want.status || code != want.code {
			t.Errorf("%v: got %d %s, want %d %s", err, status, code, want.status, want.code)
		}
	}
}

func TestUnknownErrorsAreInternalOrCallerChosenFallback(t *testing.T) {
	boom := errors.New("secret connection string")
	if s, c := render(boom); s != http.StatusInternalServerError || c != apierror.Internal {
		t.Fatalf("%d %s", s, c)
	}
	if s, c := render(boom, withFallback(http.StatusBadGateway, apierror.PaymentProvider, "x")); s != http.StatusBadGateway || c != apierror.PaymentProvider {
		t.Fatalf("%d %s", s, c)
	}
	// A matching domain error beats the fallback.
	if s, _ := render(domain.ErrNotFound, withFallback(502, "x", "y")); s != 404 {
		t.Fatal(s)
	}
}

func TestDetailAndNotFoundWording(t *testing.T) {
	gin.SetMode(gin.TestMode)
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = httptest.NewRequest("GET", "/", nil)
	respondError(c, domain.Invalid("title is required"))
	if !contains(rec.Body.String(), "title is required") {
		t.Fatalf("detail not shown: %s", rec.Body)
	}

	rec = httptest.NewRecorder()
	c, _ = gin.CreateTestContext(rec)
	c.Request = httptest.NewRequest("GET", "/", nil)
	respondError(c, domain.ErrNotFound, withNotFound("Recipe not found"))
	if !contains(rec.Body.String(), "Recipe not found") {
		t.Fatalf("custom 404 wording lost: %s", rec.Body)
	}
}

func contains(s, sub string) bool { return indexOf(s, sub) >= 0 }

func TestPanicsBecomeStandardInternalErrors(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(gin.CustomRecovery(recoverPanic))
	r.GET("/boom", func(*gin.Context) { panic("db password is hunter2") })

	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest("GET", "/boom", nil))
	if rec.Code != 500 || !contains(rec.Body.String(), apierror.Internal) || contains(rec.Body.String(), "hunter2") {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
}
