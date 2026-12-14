package restapi

import (
	"context"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/jae2274/goutils/ptr"
	provider_grpc "github.com/jyoliar-careerhub/careerhub-posting-service/api/provider"
	restapi_grpc "github.com/jyoliar-careerhub/careerhub-posting-service/api/restapi"
	"github.com/jyoliar-careerhub/careerhub-posting-service/careerhub/posting_service/provider_grpc/rpcRepo"
	"github.com/jyoliar-careerhub/careerhub-posting-service/careerhub/posting_service/provider_grpc/rpcService"
	"github.com/jyoliar-careerhub/careerhub-posting-service/careerhub/posting_service/rest_api/apirepo"
	"github.com/jyoliar-careerhub/careerhub-posting-service/careerhub/posting_service/rest_api/restapi_server"
	"github.com/jyoliar-careerhub/careerhub-posting-service/test/testutils"
	"github.com/jyoliar-careerhub/careerhub-posting-service/test/tinit"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
)

func TestRestApiService(t *testing.T) {

	t.Run("GetAllCategories", func(t *testing.T) {
		db := tinit.InitDB(t)
		provCategoryRepo := rpcRepo.NewCategoryRepo(db)
		restApiCategoryRepo := apirepo.NewCategoryRepo(db)
		// skillNameRepo := tinit.InitRestApiSkillNameRepo(t)
		restApiService := restapi_server.NewRestApiService(nil, restApiCategoryRepo, nil, nil, nil)

		mainCtx := context.Background()

		willSavedCategories := map[string][]string{
			"jumpit": {"서버/백엔드", "프론트"},
			"wanted": {"백엔드 개발자", "프론트 개발자"},
		}

		for site, categories := range willSavedCategories {
			err := provCategoryRepo.SaveCategories(mainCtx, site, categories)
			require.NoError(t, err)
		}

		// Test GetAllCategories

		categories, err := restApiService.Categories(mainCtx, &emptypb.Empty{})
		require.NoError(t, err)

		require.Len(t, categories.CategoriesBySite, len(willSavedCategories))

		for _, categoryBySite := range categories.CategoriesBySite {
			require.Equal(t, willSavedCategories[categoryBySite.Site], categoryBySite.Categories)
		}

	})

	t.Run("JobPostingDetail returns postUrl", func(t *testing.T) {
		cases := []struct {
			site      string
			postingId string
			postUrl   string
		}{
			{site: "wanted", postingId: "252996", postUrl: "https://www.wanted.co.kr/wd/252996"},
			{site: "jumpit", postingId: "55413569", postUrl: "https://jumpit.saramin.co.kr/position/55413569"},
		}

		for _, tc := range cases {
			t.Run(tc.site, func(t *testing.T) {
				// given — 마이그레이션을 적용한 DB 에 재현 절차의 공고가 저장돼 있다
				db := tinit.InitDB(t)
				mainCtx := context.Background()
				_, err := rpcRepo.NewJobPostingRepo(db).SaveHiring(mainCtx, testutils.JobPosting(tc.site, tc.postingId, []string{}, nil, nil, nil, "company"))
				require.NoError(t, err)
				restApiService := restapi_server.NewRestApiService(apirepo.NewJobPostingRepo(db), nil, nil, apirepo.NewCompanyRepo(db), apirepo.NewSiteRepo(db))

				// when
				res, err := restApiService.JobPostingDetail(mainCtx, &restapi_grpc.JobPostingDetailRequest{Site: tc.site, PostingId: tc.postingId})

				// then
				require.NoError(t, err)
				require.True(t, res.IsExist)
				require.Equal(t, tc.postUrl, res.Detail.PostUrl)
			})
		}
	})

	t.Run("JobPostingDetail keeps company fields", func(t *testing.T) {
		// given — jumpit 공고와 그 회사(CompanyUrl · CompanyLogo 있음)가 저장돼 있다
		db := tinit.InitDB(t)
		mainCtx := context.Background()
		savedPosting := testutils.JobPosting("jumpit", "55413569", []string{}, nil, nil, nil, "ligs")
		_, err := rpcRepo.NewJobPostingRepo(db).SaveHiring(mainCtx, savedPosting)
		require.NoError(t, err)
		savedCompany := &provider_grpc.Company{
			Site:        "jumpit",
			CompanyId:   savedPosting.CompanyId,
			Name:        savedPosting.CompanyName,
			CompanyUrl:  ptr.P("https://www.ligs.co.kr/"),
			Description: "ligs",
			CompanyLogo: "https://www.ligs.co.kr/logo.png",
			CreatedAt:   time.Now().Unix(),
		}
		_, err = rpcService.NewCompanyService(rpcRepo.NewCompanyRepo(db)).RegisterCompany(mainCtx, savedCompany)
		require.NoError(t, err)
		restApiService := restapi_server.NewRestApiService(apirepo.NewJobPostingRepo(db), nil, nil, apirepo.NewCompanyRepo(db), apirepo.NewSiteRepo(db))

		// when
		res, err := restApiService.JobPostingDetail(mainCtx, &restapi_grpc.JobPostingDetailRequest{Site: "jumpit", PostingId: "55413569"})

		// then
		require.NoError(t, err)
		require.True(t, res.IsExist)
		require.Equal(t, savedCompany.CompanyUrl, res.Detail.CompanyUrl)
		require.Equal(t, savedCompany.CompanyLogo, res.Detail.CompanyLogo)
		require.Equal(t, savedPosting.MainContent.Title, res.Detail.Title)
	})

	// 검색어 길이 상한 20글자 — 바이트가 아니라 글자 수 (ops-workflow#186)
	const longCompanyName = "가나다라마바사아자차카타파하거너더러머버서" // 21글자

	registerLongNamedCompany := func(t *testing.T) *restapi_server.RestApiService {
		db := tinit.InitDB(t)
		_, err := rpcService.NewCompanyService(rpcRepo.NewCompanyRepo(db)).RegisterCompany(context.Background(), &provider_grpc.Company{
			Site:        "jumpit",
			CompanyId:   "jumpit_long_name",
			Name:        longCompanyName,
			Description: "company with a 21-character name",
			CreatedAt:   time.Now().Unix(),
		})
		require.NoError(t, err)
		return restapi_server.NewRestApiService(nil, nil, nil, apirepo.NewCompanyRepo(db), nil)
	}

	t.Run("Companies rejects keyword longer than 20 characters with InvalidArgument", func(t *testing.T) {
		// given — 이름이 21글자인 회사가 있다
		restApiService := registerLongNamedCompany(t)
		keyword := longCompanyName
		require.Equal(t, 21, utf8.RuneCountInString(keyword))

		// when
		res, err := restApiService.Companies(context.Background(), &restapi_grpc.CompaniesRequest{PrefixKeyword: keyword, Limit: 5})

		// then — 이름이 일치해도 상한에서 InvalidArgument 로 거부된다
		require.Error(t, err)
		require.Equal(t, codes.InvalidArgument, status.Code(err))
		require.Nil(t, res)
	})

	t.Run("Companies returns companies if keyword is exactly 20 characters", func(t *testing.T) {
		// given — 이름이 21글자인 회사가 있고, 검색어는 그 앞 20글자(60바이트)다
		restApiService := registerLongNamedCompany(t)
		keyword := string([]rune(longCompanyName)[:20])
		require.Equal(t, 20, utf8.RuneCountInString(keyword))
		require.Greater(t, len(keyword), 20)

		// when
		res, err := restApiService.Companies(context.Background(), &restapi_grpc.CompaniesRequest{PrefixKeyword: keyword, Limit: 5})

		// then — 그 회사 하나
		require.NoError(t, err)
		require.Len(t, res.Companies, 1)
		require.Equal(t, longCompanyName, res.Companies[0].DefaultName)
	})
}
