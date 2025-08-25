.PHONY: protogen


protogen:
	@./protobuf/protogen.sh

certs:
	@./security/x509/create.sh