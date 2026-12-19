# VpnUserResponseOpenApiVpnUserResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Data** | Pointer to [**[]VpnUserResponse**](VpnUserResponse.md) | Items on the current page. | [optional] 
**MaxConcurrentUser** | Pointer to **int32** | The maximum number of concurrent users supported by VPN. | [optional] 
**SslVpnMaxConUserNum** | Pointer to **int32** | The maximum number of concurrent users supported by SSL VPN. | [optional] 
**SubnetsLimitSize** | Pointer to **int32** | The maximum number of subnets allowed for a VPN user. | [optional] 
**SupportL2TP** | Pointer to **bool** | Whether the L2TP configuration is supported by the VPN user. | [optional] 
**SupportLocalIp** | Pointer to **bool** | Whether the local IP address configuration is supported by the VPN user. | [optional] 
**SupportOpenVpn** | Pointer to **bool** | Whether the OpenVPN configuration is supported by the VPN user. | [optional] 
**SupportPptp** | Pointer to **bool** | Whether the PPTP configuration is supported by the VPN user. | [optional] 
**SupportProtocol** | Pointer to **bool** | Whether protocol configuration is supported of the VPN user | [optional] 
**SupportServerOptional** | Pointer to **bool** | Whether VPN server is optional. | [optional] 
**SupportSslVpn** | Pointer to **bool** | Whether the SSLVPN configuration is supported by the VPN user. | [optional] 

## Methods

### NewVpnUserResponseOpenApiVpnUserResponse

`func NewVpnUserResponseOpenApiVpnUserResponse() *VpnUserResponseOpenApiVpnUserResponse`

NewVpnUserResponseOpenApiVpnUserResponse instantiates a new VpnUserResponseOpenApiVpnUserResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewVpnUserResponseOpenApiVpnUserResponseWithDefaults

`func NewVpnUserResponseOpenApiVpnUserResponseWithDefaults() *VpnUserResponseOpenApiVpnUserResponse`

NewVpnUserResponseOpenApiVpnUserResponseWithDefaults instantiates a new VpnUserResponseOpenApiVpnUserResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetData

`func (o *VpnUserResponseOpenApiVpnUserResponse) GetData() []VpnUserResponse`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *VpnUserResponseOpenApiVpnUserResponse) GetDataOk() (*[]VpnUserResponse, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *VpnUserResponseOpenApiVpnUserResponse) SetData(v []VpnUserResponse)`

SetData sets Data field to given value.

### HasData

`func (o *VpnUserResponseOpenApiVpnUserResponse) HasData() bool`

HasData returns a boolean if a field has been set.

### GetMaxConcurrentUser

`func (o *VpnUserResponseOpenApiVpnUserResponse) GetMaxConcurrentUser() int32`

GetMaxConcurrentUser returns the MaxConcurrentUser field if non-nil, zero value otherwise.

### GetMaxConcurrentUserOk

`func (o *VpnUserResponseOpenApiVpnUserResponse) GetMaxConcurrentUserOk() (*int32, bool)`

GetMaxConcurrentUserOk returns a tuple with the MaxConcurrentUser field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMaxConcurrentUser

`func (o *VpnUserResponseOpenApiVpnUserResponse) SetMaxConcurrentUser(v int32)`

SetMaxConcurrentUser sets MaxConcurrentUser field to given value.

### HasMaxConcurrentUser

`func (o *VpnUserResponseOpenApiVpnUserResponse) HasMaxConcurrentUser() bool`

HasMaxConcurrentUser returns a boolean if a field has been set.

### GetSslVpnMaxConUserNum

`func (o *VpnUserResponseOpenApiVpnUserResponse) GetSslVpnMaxConUserNum() int32`

GetSslVpnMaxConUserNum returns the SslVpnMaxConUserNum field if non-nil, zero value otherwise.

### GetSslVpnMaxConUserNumOk

`func (o *VpnUserResponseOpenApiVpnUserResponse) GetSslVpnMaxConUserNumOk() (*int32, bool)`

GetSslVpnMaxConUserNumOk returns a tuple with the SslVpnMaxConUserNum field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSslVpnMaxConUserNum

`func (o *VpnUserResponseOpenApiVpnUserResponse) SetSslVpnMaxConUserNum(v int32)`

SetSslVpnMaxConUserNum sets SslVpnMaxConUserNum field to given value.

### HasSslVpnMaxConUserNum

`func (o *VpnUserResponseOpenApiVpnUserResponse) HasSslVpnMaxConUserNum() bool`

HasSslVpnMaxConUserNum returns a boolean if a field has been set.

### GetSubnetsLimitSize

`func (o *VpnUserResponseOpenApiVpnUserResponse) GetSubnetsLimitSize() int32`

GetSubnetsLimitSize returns the SubnetsLimitSize field if non-nil, zero value otherwise.

### GetSubnetsLimitSizeOk

`func (o *VpnUserResponseOpenApiVpnUserResponse) GetSubnetsLimitSizeOk() (*int32, bool)`

GetSubnetsLimitSizeOk returns a tuple with the SubnetsLimitSize field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSubnetsLimitSize

`func (o *VpnUserResponseOpenApiVpnUserResponse) SetSubnetsLimitSize(v int32)`

SetSubnetsLimitSize sets SubnetsLimitSize field to given value.

### HasSubnetsLimitSize

`func (o *VpnUserResponseOpenApiVpnUserResponse) HasSubnetsLimitSize() bool`

HasSubnetsLimitSize returns a boolean if a field has been set.

### GetSupportL2TP

`func (o *VpnUserResponseOpenApiVpnUserResponse) GetSupportL2TP() bool`

GetSupportL2TP returns the SupportL2TP field if non-nil, zero value otherwise.

### GetSupportL2TPOk

`func (o *VpnUserResponseOpenApiVpnUserResponse) GetSupportL2TPOk() (*bool, bool)`

GetSupportL2TPOk returns a tuple with the SupportL2TP field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportL2TP

`func (o *VpnUserResponseOpenApiVpnUserResponse) SetSupportL2TP(v bool)`

SetSupportL2TP sets SupportL2TP field to given value.

### HasSupportL2TP

`func (o *VpnUserResponseOpenApiVpnUserResponse) HasSupportL2TP() bool`

HasSupportL2TP returns a boolean if a field has been set.

### GetSupportLocalIp

`func (o *VpnUserResponseOpenApiVpnUserResponse) GetSupportLocalIp() bool`

GetSupportLocalIp returns the SupportLocalIp field if non-nil, zero value otherwise.

### GetSupportLocalIpOk

`func (o *VpnUserResponseOpenApiVpnUserResponse) GetSupportLocalIpOk() (*bool, bool)`

GetSupportLocalIpOk returns a tuple with the SupportLocalIp field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportLocalIp

`func (o *VpnUserResponseOpenApiVpnUserResponse) SetSupportLocalIp(v bool)`

SetSupportLocalIp sets SupportLocalIp field to given value.

### HasSupportLocalIp

`func (o *VpnUserResponseOpenApiVpnUserResponse) HasSupportLocalIp() bool`

HasSupportLocalIp returns a boolean if a field has been set.

### GetSupportOpenVpn

`func (o *VpnUserResponseOpenApiVpnUserResponse) GetSupportOpenVpn() bool`

GetSupportOpenVpn returns the SupportOpenVpn field if non-nil, zero value otherwise.

### GetSupportOpenVpnOk

`func (o *VpnUserResponseOpenApiVpnUserResponse) GetSupportOpenVpnOk() (*bool, bool)`

GetSupportOpenVpnOk returns a tuple with the SupportOpenVpn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportOpenVpn

`func (o *VpnUserResponseOpenApiVpnUserResponse) SetSupportOpenVpn(v bool)`

SetSupportOpenVpn sets SupportOpenVpn field to given value.

### HasSupportOpenVpn

`func (o *VpnUserResponseOpenApiVpnUserResponse) HasSupportOpenVpn() bool`

HasSupportOpenVpn returns a boolean if a field has been set.

### GetSupportPptp

`func (o *VpnUserResponseOpenApiVpnUserResponse) GetSupportPptp() bool`

GetSupportPptp returns the SupportPptp field if non-nil, zero value otherwise.

### GetSupportPptpOk

`func (o *VpnUserResponseOpenApiVpnUserResponse) GetSupportPptpOk() (*bool, bool)`

GetSupportPptpOk returns a tuple with the SupportPptp field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportPptp

`func (o *VpnUserResponseOpenApiVpnUserResponse) SetSupportPptp(v bool)`

SetSupportPptp sets SupportPptp field to given value.

### HasSupportPptp

`func (o *VpnUserResponseOpenApiVpnUserResponse) HasSupportPptp() bool`

HasSupportPptp returns a boolean if a field has been set.

### GetSupportProtocol

`func (o *VpnUserResponseOpenApiVpnUserResponse) GetSupportProtocol() bool`

GetSupportProtocol returns the SupportProtocol field if non-nil, zero value otherwise.

### GetSupportProtocolOk

`func (o *VpnUserResponseOpenApiVpnUserResponse) GetSupportProtocolOk() (*bool, bool)`

GetSupportProtocolOk returns a tuple with the SupportProtocol field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportProtocol

`func (o *VpnUserResponseOpenApiVpnUserResponse) SetSupportProtocol(v bool)`

SetSupportProtocol sets SupportProtocol field to given value.

### HasSupportProtocol

`func (o *VpnUserResponseOpenApiVpnUserResponse) HasSupportProtocol() bool`

HasSupportProtocol returns a boolean if a field has been set.

### GetSupportServerOptional

`func (o *VpnUserResponseOpenApiVpnUserResponse) GetSupportServerOptional() bool`

GetSupportServerOptional returns the SupportServerOptional field if non-nil, zero value otherwise.

### GetSupportServerOptionalOk

`func (o *VpnUserResponseOpenApiVpnUserResponse) GetSupportServerOptionalOk() (*bool, bool)`

GetSupportServerOptionalOk returns a tuple with the SupportServerOptional field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportServerOptional

`func (o *VpnUserResponseOpenApiVpnUserResponse) SetSupportServerOptional(v bool)`

SetSupportServerOptional sets SupportServerOptional field to given value.

### HasSupportServerOptional

`func (o *VpnUserResponseOpenApiVpnUserResponse) HasSupportServerOptional() bool`

HasSupportServerOptional returns a boolean if a field has been set.

### GetSupportSslVpn

`func (o *VpnUserResponseOpenApiVpnUserResponse) GetSupportSslVpn() bool`

GetSupportSslVpn returns the SupportSslVpn field if non-nil, zero value otherwise.

### GetSupportSslVpnOk

`func (o *VpnUserResponseOpenApiVpnUserResponse) GetSupportSslVpnOk() (*bool, bool)`

GetSupportSslVpnOk returns a tuple with the SupportSslVpn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSupportSslVpn

`func (o *VpnUserResponseOpenApiVpnUserResponse) SetSupportSslVpn(v bool)`

SetSupportSslVpn sets SupportSslVpn field to given value.

### HasSupportSslVpn

`func (o *VpnUserResponseOpenApiVpnUserResponse) HasSupportSslVpn() bool`

HasSupportSslVpn returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


