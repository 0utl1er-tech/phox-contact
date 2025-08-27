package main

import (
	"context"
	"net/http"

	contactv1connect "github.com/0utl1er-tech/phox-contact/gen/pb/contact/v1/contactv1connect"
	db "github.com/0utl1er-tech/phox-contact/gen/sqlc"
	"github.com/0utl1er-tech/phox-contact/internal/service"
	"github.com/0utl1er-tech/phox-contact/internal/util"
	"github.com/bufbuild/connect-go"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rs/zerolog/log"
	"golang.org/x/net/http2"
	"golang.org/x/net/http2/h2c"
	"golang.org/x/sync/errgroup"
)

func main() {
	cfg, err := util.LoadConfig(".")
	if err != nil {
		log.Fatal().Err(err).Msg("configのロードに失敗")
	}

	connPool, err := pgxpool.New(context.Background(), cfg.DBSource)
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to create connection pool")
	}

	queries := db.New(connPool)
	contactService := contact.NewService(queries)
	bookService := book.NewService(queries)

	// HTTPサーバーの設定
	mux := http.NewServeMux()

	// Connect-Goハンドラーを登録（認証interceptor付き）
	path, handler := contactv1connect.NewContactServiceHandler(
		contactService,
		connect.WithInterceptors(service.AuthInterceptor()),
	)
	bookPath, bookHandler := contactv1connect.NewBookServiceHandler(
		bookService,
		connect.WithInterceptors(service.AuthInterceptor()),
	)

	mux.Handle(path, handler)
	mux.Handle(bookPath, bookHandler)

	// HTTP/2対応のサーバーを作成
	server := &http.Server{
		Addr:    cfg.ConnectServerAddress,
		Handler: h2c.NewHandler(mux, &http2.Server{}),
	}

	// サーバー起動とGraceful Shutdown
	waitGroup, ctx := errgroup.WithContext(context.Background())

	waitGroup.Go(func() error {
		log.Info().Msgf("Start Connect-Go server at %s", server.Addr)
		err := server.ListenAndServe()
		if err != nil && err != http.ErrServerClosed {
			log.Error().Err(err).Msg("Connect-Go server failed to serve")
			return err
		}
		return nil
	})

	waitGroup.Go(func() error {
		<-ctx.Done()
		log.Info().Msg("Graceful shutdown Connect-Go server")
		err := server.Shutdown(context.Background())
		if err != nil {
			log.Error().Err(err).Msg("Failed to shutdown server gracefully")
			return err
		}
		log.Info().Msg("Connect-Go server is stopped")
		return nil
	})

	err = waitGroup.Wait()
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to wait")
	}
}
