package apirepo

import (
	"context"
	"testing"
	"time"

	provider_grpc "github.com/jyoliar-careerhub/careerhub-posting-service/api/provider"
	"github.com/jyoliar-careerhub/careerhub-posting-service/careerhub/posting_service/provider_grpc/rpcRepo"
	"github.com/jyoliar-careerhub/careerhub-posting-service/careerhub/posting_service/provider_grpc/rpcService"
	"github.com/jyoliar-careerhub/careerhub-posting-service/careerhub/posting_service/rest_api/apirepo"
	"github.com/jyoliar-careerhub/careerhub-posting-service/test/tinit"
	"github.com/jae2274/goutils/ptr"
	"github.com/stretchr/testify/require"
)

func TestCompanyRepo(t *testing.T) {
	t.Run("return isExisted false if company not exists", func(t *testing.T) {
		mainCtx := context.TODO()
		companyRepo := apirepo.NewCompanyRepo(tinit.InitDB(t))

		companyOpt, err := companyRepo.FindByCompanySiteID(mainCtx, "jumpit", "1234")

		require.NoError(t, err)
		require.False(t, companyOpt.IsPresent())
	})

	sampleCompany := &provider_grpc.Company{
		Site:       "jumpit",
		CompanyId:  "jumpit_company1",
		Name:       "gogule",
		CompanyUrl: ptr.P("https://www.gogule.com"),
		CompanyImages: []string{
			"https://www.gogule.com/images/1.jpg",
			"https://www.gogule.com/images/2.jpg",
		},
		Description: "gogule is a company by jumpit",
		CompanyLogo: "https://www.gogule.com/logo.jpg",
		CreatedAt:   time.Now().Unix(),
	}

	t.Run("return isExisted true if company exists", func(t *testing.T) {
		mainCtx := context.TODO()
		db := tinit.InitDB(t)
		companyRepo := apirepo.NewCompanyRepo(db)

		providerCompanySvc := rpcService.NewCompanyService(rpcRepo.NewCompanyRepo(db))

		_, err := providerCompanySvc.RegisterCompany(mainCtx, sampleCompany)
		require.NoError(t, err)
		companyOpt, err := companyRepo.FindByCompanySiteID(mainCtx, sampleCompany.Site, sampleCompany.CompanyId)

		require.NoError(t, err)
		require.True(t, companyOpt.IsPresent())

		require.Equal(t, sampleCompany.Name, companyOpt.GetPtr().CompanyName)
		require.Equal(t, sampleCompany.CompanyUrl, companyOpt.GetPtr().CompanyUrl)
		require.Equal(t, sampleCompany.CompanyLogo, companyOpt.GetPtr().CompanyLogo)
	})

	t.Run("return empty if nothing registered", func(t *testing.T) {
		mainCtx := context.TODO()
		companyRepo := apirepo.NewCompanyRepo(tinit.InitDB(t))

		companies, err := companyRepo.FindByPrefixCompanyName(mainCtx, "not_exist", 100)

		require.NoError(t, err)
		require.Empty(t, companies)
	})

	sampleCompanies := []*provider_grpc.Company{
		{
			Site:       "jumpit",
			CompanyId:  "jumpit_company1",
			Name:       "helloWorld",
			CompanyUrl: ptr.P("https://www.gogule.com"),
			CompanyImages: []string{
				"https://www.gogule.com/images/1.jpg",
			},
			Description: "gogule is a company by jumpit",
			CompanyLogo: "https://www.gogule.com/logo.jpg",
			CreatedAt:   time.Now().Unix(),
		},
		{
			Site:       "wanted",
			CompanyId:  "wanted_company1",
			Name:       "helloWorld",
			CompanyUrl: ptr.P("https://www.gogule.com"),
			CompanyImages: []string{
				"https://www.gogule.com/images/1.jpg",
			},
			Description: "gogule is a company by jumpit",
			CompanyLogo: "https://www.gogule.com/logo.jpg",
			CreatedAt:   time.Now().Unix(),
		},
		{
			Site:       "wanted",
			CompanyId:  "wanted_company2",
			Name:       "helloCompany",
			CompanyUrl: ptr.P("https://www.gogule2.com"),
			CompanyImages: []string{
				"https://www.gogule2.com/images/1.jpg",
			},
			Description: "gogule2 is a company by jumpit",
			CompanyLogo: "https://www.gogule2.com/logo.jpg",
			CreatedAt:   time.Now().Unix(),
		},
		{
			Site:       "jobkorea",
			CompanyId:  "jobkorea_company3",
			Name:       "hiCompany",
			CompanyUrl: ptr.P("https://www.gogule2.com"),
			CompanyImages: []string{
				"https://www.gogule2.com/images/1.jpg",
			},
			Description: "gogule2 is a company by jumpit",
			CompanyLogo: "https://www.gogule2.com/logo.jpg",
			CreatedAt:   time.Now().Unix(),
		},
		// 정규식 특수문자가 든 이름 — 검색어가 글자 그대로 다뤄지는지 가른다 (ops-workflow#186)
		{
			Site:          "jumpit",
			CompanyId:     "jumpit_company_dot",
			Name:          "a.b",
			CompanyImages: []string{},
			Description:   "name with a regex metacharacter",
			CompanyLogo:   "https://www.ab.com/logo.jpg",
			CreatedAt:     time.Now().Unix(),
		},
		{
			Site:          "jumpit",
			CompanyId:     "jumpit_company_x",
			Name:          "axb",
			CompanyImages: []string{},
			Description:   "matches a.b only as a regex",
			CompanyLogo:   "https://www.axb.com/logo.jpg",
			CreatedAt:     time.Now().Unix(),
		},
		{
			Site:          "jumpit",
			CompanyId:     "jumpit_company_paren",
			Name:          "foo(bar)",
			CompanyImages: []string{},
			Description:   "name with a parenthesis",
			CompanyLogo:   "https://www.foobar.com/logo.jpg",
			CreatedAt:     time.Now().Unix(),
		},
	}

	t.Run("return companies if keyword not matched", func(t *testing.T) {
		mainCtx := context.TODO()
		db := tinit.InitDB(t)
		companyRepo := apirepo.NewCompanyRepo(db)

		providerCompanySvc := rpcService.NewCompanyService(rpcRepo.NewCompanyRepo(db))

		for _, company := range sampleCompanies {
			isRegistered, err := providerCompanySvc.RegisterCompany(mainCtx, company)
			require.NoError(t, err)
			require.True(t, isRegistered)
		}

		companies, err := companyRepo.FindByPrefixCompanyName(mainCtx, "not_exist", 100)

		require.NoError(t, err)
		require.Len(t, companies, 0)
	})

	t.Run("return companies if keyword matched", func(t *testing.T) {
		mainCtx := context.TODO()
		db := tinit.InitDB(t)
		companyRepo := apirepo.NewCompanyRepo(db)

		providerCompanySvc := rpcService.NewCompanyService(rpcRepo.NewCompanyRepo(db))

		for _, company := range sampleCompanies {
			isRegistered, err := providerCompanySvc.RegisterCompany(mainCtx, company)
			require.NoError(t, err)
			require.True(t, isRegistered)
		}

		companies, err := companyRepo.FindByPrefixCompanyName(mainCtx, "hello", 100)

		require.NoError(t, err)
		require.Len(t, companies, 2)

		require.Equal(t, "helloWorld", companies[0].DefaultName)
		require.Len(t, companies[0].SiteCompanies, 2)

		require.Equal(t, "jumpit", companies[0].SiteCompanies[0].Site)
		require.Equal(t, "jumpit_company1", companies[0].SiteCompanies[0].CompanyId)
		require.Equal(t, "helloWorld", companies[0].SiteCompanies[0].CompanyName)

		require.Equal(t, "wanted", companies[0].SiteCompanies[1].Site)
		require.Equal(t, "wanted_company1", companies[0].SiteCompanies[1].CompanyId)
		require.Equal(t, "helloWorld", companies[0].SiteCompanies[1].CompanyName)

		require.Equal(t, "helloCompany", companies[1].DefaultName)
		require.Len(t, companies[1].SiteCompanies, 1)
		require.Equal(t, "wanted", companies[1].SiteCompanies[0].Site)
		require.Equal(t, "wanted_company2", companies[1].SiteCompanies[0].CompanyId)
		require.Equal(t, "helloCompany", companies[1].SiteCompanies[0].CompanyName)

		companies, err = companyRepo.FindByPrefixCompanyName(mainCtx, "company", 100)

		require.NoError(t, err)
		require.Len(t, companies, 2)

		require.Equal(t, "helloCompany", companies[0].DefaultName)
		require.Len(t, companies[0].SiteCompanies, 1)
		require.Equal(t, "wanted", companies[0].SiteCompanies[0].Site)
		require.Equal(t, "wanted_company2", companies[0].SiteCompanies[0].CompanyId)
		require.Equal(t, "helloCompany", companies[0].SiteCompanies[0].CompanyName)

		require.Equal(t, "hiCompany", companies[1].DefaultName)
		require.Len(t, companies[1].SiteCompanies, 1)
		require.Equal(t, "jobkorea", companies[1].SiteCompanies[0].Site)
		require.Equal(t, "jobkorea_company3", companies[1].SiteCompanies[0].CompanyId)
		require.Equal(t, "hiCompany", companies[1].SiteCompanies[0].CompanyName)
	})

	t.Run("return companies if keyword matched with limit", func(t *testing.T) {
		mainCtx := context.TODO()
		db := tinit.InitDB(t)
		companyRepo := apirepo.NewCompanyRepo(db)

		providerCompanySvc := rpcService.NewCompanyService(rpcRepo.NewCompanyRepo(db))

		for _, company := range sampleCompanies {
			isRegistered, err := providerCompanySvc.RegisterCompany(mainCtx, company)
			require.NoError(t, err)
			require.True(t, isRegistered)
		}

		companies, err := companyRepo.FindByPrefixCompanyName(mainCtx, "hello", 1)

		require.NoError(t, err)
		require.Len(t, companies, 1)

		require.Equal(t, "helloWorld", companies[0].DefaultName)
		require.Len(t, companies[0].SiteCompanies, 2)
		require.Equal(t, "jumpit", companies[0].SiteCompanies[0].Site)
		require.Equal(t, "jumpit_company1", companies[0].SiteCompanies[0].CompanyId)
		require.Equal(t, "wanted", companies[0].SiteCompanies[1].Site)
		require.Equal(t, "wanted_company1", companies[0].SiteCompanies[1].CompanyId)
	})

	// 검색어는 정규식이 아니라 글자 그대로다 (ops-workflow#186)
	registerSampleCompanies := func(t *testing.T) apirepo.CompanyRepo {
		mainCtx := context.TODO()
		db := tinit.InitDB(t)
		providerCompanySvc := rpcService.NewCompanyService(rpcRepo.NewCompanyRepo(db))

		for _, company := range sampleCompanies {
			isRegistered, err := providerCompanySvc.RegisterCompany(mainCtx, company)
			require.NoError(t, err)
			require.True(t, isRegistered)
		}

		return apirepo.NewCompanyRepo(db)
	}

	defaultNames := func(companies []*apirepo.CompanySummary) []string {
		names := make([]string, 0, len(companies))
		for _, company := range companies {
			names = append(names, company.DefaultName)
		}
		return names
	}

	t.Run("return no companies if keyword is regex pattern", func(t *testing.T) {
		// given — 정규식 h.*d 로는 helloWorld 가 일치하지만, 그 글자열을 이름에 담은 회사는 없다
		mainCtx := context.TODO()
		companyRepo := registerSampleCompanies(t)

		// when
		companies, err := companyRepo.FindByPrefixCompanyName(mainCtx, "h.*d", 100)

		// then — helloWorld 를 찾지 않는다
		require.NoError(t, err)
		require.Empty(t, companies)
	})

	t.Run("return only literally matched companies if keyword has regex metacharacter", func(t *testing.T) {
		// given — a.b 와, 정규식 a.b 로만 일치하는 axb 가 있다
		mainCtx := context.TODO()
		companyRepo := registerSampleCompanies(t)

		// when
		companies, err := companyRepo.FindByPrefixCompanyName(mainCtx, "a.b", 100)

		// then — a.b 하나만, axb 는 없다
		require.NoError(t, err)
		require.Equal(t, []string{"a.b"}, defaultNames(companies))
	})

	t.Run("return no error if keyword is invalid regex", func(t *testing.T) {
		for _, keyword := range []string{"[", "*", `\`} {
			t.Run(keyword, func(t *testing.T) {
				// given — 어느 이름에도 이 글자가 없다
				mainCtx := context.TODO()
				companyRepo := registerSampleCompanies(t)

				// when
				companies, err := companyRepo.FindByPrefixCompanyName(mainCtx, keyword, 100)

				// then — 오류 없이 빈 목록
				require.NoError(t, err)
				require.Empty(t, companies)
			})
		}
	})

	t.Run("return companies containing keyword if keyword is invalid regex", func(t *testing.T) {
		// given — 이름에 ( 가 든 foo(bar) 가 있다
		mainCtx := context.TODO()
		companyRepo := registerSampleCompanies(t)

		// when
		companies, err := companyRepo.FindByPrefixCompanyName(mainCtx, "(", 100)

		// then — 오류 없이 foo(bar) 하나
		require.NoError(t, err)
		require.Equal(t, []string{"foo(bar)"}, defaultNames(companies))
	})

	t.Run("match keyword with regex metacharacter case-insensitively", func(t *testing.T) {
		// given — 소문자 이름 a.b 와 axb 가 있다
		mainCtx := context.TODO()
		companyRepo := registerSampleCompanies(t)

		// when
		companies, err := companyRepo.FindByPrefixCompanyName(mainCtx, "A.B", 100)

		// then — 대문자 검색어가 a.b 하나를 찾는다
		require.NoError(t, err)
		require.Equal(t, []string{"a.b"}, defaultNames(companies))
	})
}
