package handler

import (
	"context"
	"emoshop/internal/model"
	"emoshop/internal/repository"
	"emoshop/internal/service"
	"emoshop/pkg/pb"

	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type productGrpcHandler struct {
	productService service.ProductService
	pb.UnimplementedProductServiceServer
}

func NewProductGrpcHandler(productService service.ProductService) *productGrpcHandler {
	return &productGrpcHandler{productService: productService}
}

func (h *productGrpcHandler) CreateProduct(ctx context.Context, req *pb.CreateProductReq) (*pb.Product, error) {
	input := model.Product{
		Name:   req.GetName(),
		Price:  float64(req.GetPrice()),
		ImageUrl:  req.GetImageUrl(),
		Stock:  req.GetStock(),
		Detail: req.GetDetail(),
	}

	res, err := h.productService.CreateProduct(ctx, input)
	if err != nil {
		return nil, err
	}

	return &pb.Product{
		ProductId: res.ProductID,
		Name:      res.Name,
		Price:     float32(res.Price),
		ImageUrl:  res.ImageUrl,
		Stock:     res.Stock,
		Detail:    res.Detail,
		CreatedAt: timestamppb.New(res.CreatedAt),
	}, nil
}

func (h *productGrpcHandler) GetAllProducts(ctx context.Context, req *pb.ProductByIdReq) (*pb.AllProductsRes, error) {
	res, err := h.productService.GetAllProducts(ctx, req.GetProductId())
	if err != nil {
		return nil, err
	}

	var products []*pb.Product
	for i := 0; i < len(res.Products); i++ {
		products = append(products, &pb.Product{
		ProductId: res.Products[i].ProductID,
		Name:      res.Products[i].Name,
		Price:     float32(res.Products[i].Price),
		ImageUrl:  res.Products[i].ImageUrl,
		Stock:     res.Products[i].Stock,
		Detail:    res.Products[i].Detail,
		CreatedAt: timestamppb.New(res.Products[i].CreatedAt),
		})
	}

	return &pb.AllProductsRes{
		Products: products,
		NextPage: res.NextPage,
	}, nil
}

func (h *productGrpcHandler) GetProductById(ctx context.Context, req *pb.ProductByIdReq) (*pb.Product, error) {
	res, err := h.productService.GetProductById(ctx, req.GetProductId())
	if err != nil {
		return nil, err
	}

	return &pb.Product{
		ProductId: res.ProductID,
		Name:      res.Name,
		Price:     float32(res.Price),
		ImageUrl:  res.ImageUrl,
		Stock:     res.Stock,
		Detail:    res.Detail,
		CreatedAt: timestamppb.New(res.CreatedAt),
	}, nil
}

func (h *productGrpcHandler) UpdateProductStock(ctx context.Context, req *pb.UpdateProductStockReq) (*emptypb.Empty, error) {
	var items []repository.StockAdjustment

	for i := 0; i < len(req.GetItems()); i++ {
		item := req.GetItems()[i]
		
		items = append(items, repository.StockAdjustment{
			ProductID:  item.GetProductId(),
			StockAmount: item.GetChangeStock(),
		})
	}

	if err := h.productService.UpdateProductStock(ctx, items); err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

