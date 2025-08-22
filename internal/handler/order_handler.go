package handler

import (
	"context"
	"emoshop/internal/config"
	"emoshop/internal/model"
	"emoshop/internal/repository"
	"emoshop/internal/service"
	"emoshop/pkg/middleware"
	"emoshop/pkg/pb"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type orderGrpcHandler struct {
	productService 	service.ProductService
	cartService 	service.CartService
	orderService 	service.OrderService
	tokenManager 	service.TokenManager 
	config 			config.ProductCartOrderConfig
	pb.UnimplementedOrderServiceServer
}

func NewOrderGrpcHandler(orderService service.OrderService, productService service.ProductService, cartService service.CartService, config config.ProductCartOrderConfig) *orderGrpcHandler {
	tokenManager := service.NewTokenManager(config.SecretKey)

	return &orderGrpcHandler{
		productService: productService,
		cartService: cartService,
		orderService: orderService,
		tokenManager: tokenManager,
		config:       config,
	}
}

func (h *orderGrpcHandler) ConfirmOrder(ctx context.Context, req *pb.ConfirmOrderReq) (*pb.ConfirmOrderRes, error) {
	user, err := middleware.AuthorizeUser(ctx, h.tokenManager)
	if err != nil {
		return nil, err
	}

	var (
		input        []model.Order
		stockAdjusts  []repository.StockAdjustment
		totalPrice    float64
	)

	for i := 0; i < len(req.OrderItems); i++ {
		item := req.OrderItems[i]

		carts, err := h.cartService.GetCarts(ctx, user)
		if err != nil {
			return nil, status.Errorf(codes.Internal, "failed to get cart: %v", err)
		}

		var selectedCart *model.Cart
		for j := 0; j < len(carts); j++ {
			if carts[j].CartID == item.CartId {
				selectedCart = &carts[j]
				break
			}
		}

		if selectedCart == nil {
			return nil, status.Errorf(codes.NotFound, "cart_id %d not found for user", item.CartId)
		}

		input = append(input, model.Order{
			ProductID: selectedCart.ProductID,
			Qty:       item.Qty,
			Username:  user,
		})

		stockAdjusts = append(stockAdjusts, repository.StockAdjustment{
			ProductID:   selectedCart.ProductID,
			StockAmount: -int64(item.Qty),
		})

		totalPrice += float64(item.Qty) * selectedCart.Product.Price
	}

	// ลด stock
	if err := h.productService.UpdateProductStock(ctx, stockAdjusts); err != nil {
		return nil, status.Errorf(codes.Internal, "failed to update stock: %v", err)
	}

	// ลบ cart ของ user ทั้งหมด
	if err := h.cartService.DeleteCartAfterOrder(ctx, user); err != nil {
		return nil, status.Errorf(codes.Internal, "failed to delete cart: %v", err)
	}

	// บันทึก order
	res, err := h.orderService.CreateConfirmOrder(ctx, input)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to create order: %v", err)
	}

	var orders []*pb.Order
	for i := 0; i < len(res); i++ {
		order := res[i]
		orders = append(orders, &pb.Order{
			OrderId:   order.OrderID,
			ProductId: order.ProductID,
			Product: &pb.Product{
				ProductId: order.Product.ProductID,
				Name:      order.Product.Name,
				Price:     float32(order.Product.Price),
				ImageUrl:  order.Product.ImageUrl,
				Stock:     order.Product.Stock,
				Detail:    order.Product.Detail,
				CreatedAt: timestamppb.New(order.Product.CreatedAt),
			},
			Qty:       order.Qty,
			CreatedAt: timestamppb.New(order.CreatedAt),
		})
	}

	return &pb.ConfirmOrderRes{
		Orders:     orders,
		TotalPrice: float32(totalPrice),
	}, nil
}


// func (h *orderGrpcHandler) ConfirmOrder(ctx context.Context, req *pb.ConfirmOrderReq) (*pb.ConfirmOrderRes, error) {
// 	user, err := middleware.AuthorizeUser(ctx, h.tokenManager)
// 	if err != nil {
// 		return nil, err
// 	}

// 	// ดึง cart ทั้งหมดของผู้ใช้
// 	cartRes, err := h.cartService.GetCarts(ctx, user)
// 	if err != nil {
//  		return nil, err
	
// 	}

// 	cartMap := make(map[int64]model.Cart)
// 	for _, cart := range cartRes {
// 		cartMap[cart.CartID] = cart
// 	}

// 	var input []model.Order
// 	var adjustStock []*pb.ProductStockAdjustment

// 	items := req.GetOrderItems()
// 	for i := 0; i < len(items); i++ {
// 		item := items[i]

// 		cart, ok := cartMap[item.GetCartId()]
// 		if !ok {
// 			return nil, status.Errorf(codes.NotFound, "cart_id %d not found", item.GetCartId())
// 		}

// 		input = append(input, model.Order{
// 			Username: user,
// 			ProductID: item.GetCartId(),
// 			Qty: item.GetQty(),
// 		})

		
// 	}

// 	res, err := h.orderService.CreateConfirmOrder(ctx, input)
// 	if err != nil {
// 		return nil, err
// 	}

	

// 	var orders []*pb.Order
// 	var totalPrice float32
// 	for i := 0; i < len(res); i++ {
// 		order := res[i]
// 		orders = append(orders, &pb.Order{
// 			OrderId:   int64(order.OrderID),
// 			ProductId: int64(order.ProductID),
// 			Product: &pb.Product{
// 				ProductId: order.Product.ProductID,
// 				Name:      order.Product.Name,
// 				Price:     float32(order.Product.Price),
// 				ImageUrl:  order.Product.ImageUrl,
// 				Stock:     order.Product.Stock,
// 				Detail:    order.Product.Detail,
// 				CreatedAt: timestamppb.New(order.Product.CreatedAt),
// 			},
// 			Qty:       order.Qty,
// 			CreatedAt: timestamppb.New(order.CreatedAt),
// 		})
// 		totalPrice += float32(order.Product.Price) * float32(order.Qty)
// 	}
// 	return &pb.ConfirmOrderRes{
// 		Orders:     orders,
// 		TotalPrice: totalPrice,
// 	}, nil
// }