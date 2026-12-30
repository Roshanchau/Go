package provider

import (
	"github.com/samber/do"
	"gorm.io/gorm"

	"gin-api-service/api/v1/controller"
	queryiface "gin-api-service/core/interface/query"
	repositoryiface "gin-api-service/core/interface/repository"
	"gin-api-service/query"
	"gin-api-service/repository"
	"gin-api-service/service"
	"gin-api-service/support/constant"
)

func SetupAlbumDependencies(injector *do.Injector) {
	do.Provide(injector, func(i *do.Injector) (repositoryiface.AlbumRepository, error) {
		db := do.MustInvokeNamed[*gorm.DB](i, constant.DBInjectorKey)
		return repository.NewAlbumRepository(db), nil
	})

	do.Provide(injector, func(i *do.Injector) (queryiface.AlbumQuery, error) {
		db := do.MustInvokeNamed[*gorm.DB](i, constant.DBInjectorKey)
		return query.NewAlbumQuery(db), nil
	})

	do.Provide(injector, func(i *do.Injector) (service.AlbumService, error) {
		albumR := do.MustInvoke[repositoryiface.AlbumRepository](i)
		albumQ := do.MustInvoke[queryiface.AlbumQuery](i)
		return service.NewAlbumService(albumR, albumQ), nil
	})

	do.Provide(injector, func(i *do.Injector) (controller.AlbumController, error) {
		albumS := do.MustInvoke[service.AlbumService](i)
		return controller.NewAlbumController(albumS), nil
	})
}
