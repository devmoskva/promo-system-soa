

package postspb

import (
	context "context"
	grpc "google.golang.org/grpc"
	codes "google.golang.org/grpc/codes"
	status "google.golang.org/grpc/status"
)



const _ = grpc.SupportPackageIsVersion7




type PostsServiceClient interface {
	CreatePromo(ctx context.Context, in *CreatePromoRequest, opts ...grpc.CallOption) (*CreatePromoResponse, error)
	GetPromo(ctx context.Context, in *GetPromoRequest, opts ...grpc.CallOption) (*GetPromoResponse, error)
	ListPromos(ctx context.Context, in *ListPromosRequest, opts ...grpc.CallOption) (*ListPromosResponse, error)
	DeletePromo(ctx context.Context, in *DeletePromoRequest, opts ...grpc.CallOption) (*DeletePromoResponse, error)
}

type postsServiceClient struct {
	cc grpc.ClientConnInterface
}

func NewPostsServiceClient(cc grpc.ClientConnInterface) PostsServiceClient {
	return &postsServiceClient{cc}
}

func (c *postsServiceClient) CreatePromo(ctx context.Context, in *CreatePromoRequest, opts ...grpc.CallOption) (*CreatePromoResponse, error) {
	out := new(CreatePromoResponse)
	err := c.cc.Invoke(ctx, "/posts.v1.PostsService/CreatePromo", in, out, opts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *postsServiceClient) GetPromo(ctx context.Context, in *GetPromoRequest, opts ...grpc.CallOption) (*GetPromoResponse, error) {
	out := new(GetPromoResponse)
	err := c.cc.Invoke(ctx, "/posts.v1.PostsService/GetPromo", in, out, opts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *postsServiceClient) ListPromos(ctx context.Context, in *ListPromosRequest, opts ...grpc.CallOption) (*ListPromosResponse, error) {
	out := new(ListPromosResponse)
	err := c.cc.Invoke(ctx, "/posts.v1.PostsService/ListPromos", in, out, opts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *postsServiceClient) DeletePromo(ctx context.Context, in *DeletePromoRequest, opts ...grpc.CallOption) (*DeletePromoResponse, error) {
	out := new(DeletePromoResponse)
	err := c.cc.Invoke(ctx, "/posts.v1.PostsService/DeletePromo", in, out, opts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}




type PostsServiceServer interface {
	CreatePromo(context.Context, *CreatePromoRequest) (*CreatePromoResponse, error)
	GetPromo(context.Context, *GetPromoRequest) (*GetPromoResponse, error)
	ListPromos(context.Context, *ListPromosRequest) (*ListPromosResponse, error)
	DeletePromo(context.Context, *DeletePromoRequest) (*DeletePromoResponse, error)
	mustEmbedUnimplementedPostsServiceServer()
}


type UnimplementedPostsServiceServer struct {
}

func (UnimplementedPostsServiceServer) CreatePromo(context.Context, *CreatePromoRequest) (*CreatePromoResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method CreatePromo not implemented")
}
func (UnimplementedPostsServiceServer) GetPromo(context.Context, *GetPromoRequest) (*GetPromoResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method GetPromo not implemented")
}
func (UnimplementedPostsServiceServer) ListPromos(context.Context, *ListPromosRequest) (*ListPromosResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method ListPromos not implemented")
}
func (UnimplementedPostsServiceServer) DeletePromo(context.Context, *DeletePromoRequest) (*DeletePromoResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method DeletePromo not implemented")
}
func (UnimplementedPostsServiceServer) mustEmbedUnimplementedPostsServiceServer() {}




type UnsafePostsServiceServer interface {
	mustEmbedUnimplementedPostsServiceServer()
}

func RegisterPostsServiceServer(s *grpc.Server, srv PostsServiceServer) {
	s.RegisterService(&_PostsService_serviceDesc, srv)
}

func _PostsService_CreatePromo_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(CreatePromoRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(PostsServiceServer).CreatePromo(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: "/posts.v1.PostsService/CreatePromo",
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(PostsServiceServer).CreatePromo(ctx, req.(*CreatePromoRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _PostsService_GetPromo_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(GetPromoRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(PostsServiceServer).GetPromo(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: "/posts.v1.PostsService/GetPromo",
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(PostsServiceServer).GetPromo(ctx, req.(*GetPromoRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _PostsService_ListPromos_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(ListPromosRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(PostsServiceServer).ListPromos(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: "/posts.v1.PostsService/ListPromos",
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(PostsServiceServer).ListPromos(ctx, req.(*ListPromosRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _PostsService_DeletePromo_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(DeletePromoRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(PostsServiceServer).DeletePromo(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: "/posts.v1.PostsService/DeletePromo",
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(PostsServiceServer).DeletePromo(ctx, req.(*DeletePromoRequest))
	}
	return interceptor(ctx, in, info, handler)
}

var _PostsService_serviceDesc = grpc.ServiceDesc{
	ServiceName: "posts.v1.PostsService",
	HandlerType: (*PostsServiceServer)(nil),
	Methods: []grpc.MethodDesc{
		{
			MethodName: "CreatePromo",
			Handler:    _PostsService_CreatePromo_Handler,
		},
		{
			MethodName: "GetPromo",
			Handler:    _PostsService_GetPromo_Handler,
		},
		{
			MethodName: "ListPromos",
			Handler:    _PostsService_ListPromos_Handler,
		},
		{
			MethodName: "DeletePromo",
			Handler:    _PostsService_DeletePromo_Handler,
		},
	},
	Streams:  []grpc.StreamDesc{},
	Metadata: "proto/posts/posts.proto",
}
