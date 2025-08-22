package handler

import (
	"context"
	"emoshop/internal/config"
	"emoshop/internal/model"
	"emoshop/internal/service"
	"emoshop/pkg/middleware"
	"emoshop/pkg/pb"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type cartGrpcHandler struct {
	cartService service.CartService
	tokenManager service.TokenManager 
	config config.ProductCartOrderConfig
	pb.UnimplementedCartServiceServer
}

func NewCartGrpcHandler(cartService service.CartService, config config.ProductCartOrderConfig) *cartGrpcHandler {
	tokenManager := service.NewTokenManager(config.SecretKey)

	return &cartGrpcHandler{
		cartService: cartService,
		config: config,
		tokenManager: tokenManager,
	}
}

func (h *cartGrpcHandler) ManageCartItem(ctx context.Context, req *pb.ManageCartItemReq) (*pb.CartsRes, error) {
	user, err := middleware.AuthorizeUser(ctx, h.tokenManager)
	if err != nil {
		return nil, err
	}

	input := model.Cart{
		Username: user,
		ProductID: req.GetProductId(),
		Qty:       req.GetQty(),
	}

	carts, err := h.cartService.ManageCartItem(ctx, input)
	if err != nil {
		return nil, err
	}

	cartItems := []*pb.Cart{
		{
			CartId:    int64(carts.CartID),
			ProductId: int64(carts.ProductID),
			Qty:       carts.Qty,
			Product: &pb.Product{
				ProductId: carts.Product.ProductID,
				Name:      carts.Product.Name,
				Price:     float32(carts.Product.Price),
				ImageUrl:  carts.Product.ImageUrl,
				Stock:     carts.Product.Stock,
				Detail:    carts.Product.Detail,
				CreatedAt: timestamppb.New(carts.Product.CreatedAt),
			},
			CreatedAt: timestamppb.New(carts.CreatedAt),
		},
	}

	return &pb.CartsRes{CartItems: cartItems}, nil
}

func (h *cartGrpcHandler) GetCarts(ctx context.Context, empty *emptypb.Empty) (*pb.CartsRes, error) {
	user, err := middleware.AuthorizeUser(ctx, h.tokenManager)
	if err != nil {
		return nil, err
	}

	res, err := h.cartService.GetCarts(ctx, user)
	if err != nil {
		return nil, err
	}

	var cartItems []*pb.Cart
	for i := 0; i < len(res); i++ {
		cart := res[i]
		cartItems = append(cartItems, &pb.Cart{
			CartId:    int64(cart.CartID),
			ProductId: int64(cart.ProductID),
			Qty:       cart.Qty,
			Product: &pb.Product{
				ProductId: cart.Product.ProductID,
				Name:      cart.Product.Name,
				Price:     float32(cart.Product.Price),
				ImageUrl:  cart.Product.ImageUrl,
				Stock:     cart.Product.Stock,
				Detail:    cart.Product.Detail,
				CreatedAt: timestamppb.New(cart.Product.CreatedAt),
			},
			CreatedAt: timestamppb.New(cart.CreatedAt),
		})
	}

	return &pb.CartsRes{CartItems: cartItems}, nil
}

func (h *cartGrpcHandler) DeleteCart(ctx context.Context, req *pb.CartIdReq) (*emptypb.Empty, error) {
	_, err := middleware.AuthorizeUser(ctx, h.tokenManager)
	if err != nil {
		return nil, err
	}

	err = h.cartService.DeleteCart(ctx, req.GetCartId())
	if err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

func (h *cartGrpcHandler) DeleteCartAfterOrder(ctx context.Context, empty *emptypb.Empty) (*emptypb.Empty, error) {
	user, err := middleware.AuthorizeUser(ctx, h.tokenManager)
	if err != nil {
		return nil, err
	}

	if err := h.cartService.DeleteCartAfterOrder(ctx, user); err != nil {
		return nil, status.Errorf(codes.Internal, "failed to delete carts after order: %v", err)
	}

	return &emptypb.Empty{}, nil
}