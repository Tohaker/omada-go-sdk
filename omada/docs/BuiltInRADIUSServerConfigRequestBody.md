# BuiltInRADIUSServerConfigRequestBody

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AuthServerPort** | **int32** | Server port. | 
**CustomAddress** | Pointer to **string** | Customize server address, required when parameter [serverAddressType] is 1. | [optional] 
**Enable** | **bool** | Whether the Built-In RADIUS server is enabled. | 
**LimitProxyState** | Pointer to **bool** | Proxy-State parameter limit status | [optional] 
**RadiusServerCertificate** | Pointer to [**RADIUSServerCertificateSetting**](RADIUSServerCertificateSetting.md) | RADIUS server certificate | [optional] 
**RequireMessageAuthenticator** | Pointer to **bool** | Message-Authenticator parameter verification enable status | [optional] 
**Secret** | **string** | Server secret. | 
**ServerAddressType** | **int32** | Built In RADIUS server address type, 0: Auto generated, 1: Custom | 
**TunnelReplyEnable** | **bool** | Whether the Tunneled Reply is enabled. | 

## Methods

### NewBuiltInRADIUSServerConfigRequestBody

`func NewBuiltInRADIUSServerConfigRequestBody(authServerPort int32, enable bool, secret string, serverAddressType int32, tunnelReplyEnable bool, ) *BuiltInRADIUSServerConfigRequestBody`

NewBuiltInRADIUSServerConfigRequestBody instantiates a new BuiltInRADIUSServerConfigRequestBody object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewBuiltInRADIUSServerConfigRequestBodyWithDefaults

`func NewBuiltInRADIUSServerConfigRequestBodyWithDefaults() *BuiltInRADIUSServerConfigRequestBody`

NewBuiltInRADIUSServerConfigRequestBodyWithDefaults instantiates a new BuiltInRADIUSServerConfigRequestBody object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAuthServerPort

`func (o *BuiltInRADIUSServerConfigRequestBody) GetAuthServerPort() int32`

GetAuthServerPort returns the AuthServerPort field if non-nil, zero value otherwise.

### GetAuthServerPortOk

`func (o *BuiltInRADIUSServerConfigRequestBody) GetAuthServerPortOk() (*int32, bool)`

GetAuthServerPortOk returns a tuple with the AuthServerPort field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAuthServerPort

`func (o *BuiltInRADIUSServerConfigRequestBody) SetAuthServerPort(v int32)`

SetAuthServerPort sets AuthServerPort field to given value.


### GetCustomAddress

`func (o *BuiltInRADIUSServerConfigRequestBody) GetCustomAddress() string`

GetCustomAddress returns the CustomAddress field if non-nil, zero value otherwise.

### GetCustomAddressOk

`func (o *BuiltInRADIUSServerConfigRequestBody) GetCustomAddressOk() (*string, bool)`

GetCustomAddressOk returns a tuple with the CustomAddress field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCustomAddress

`func (o *BuiltInRADIUSServerConfigRequestBody) SetCustomAddress(v string)`

SetCustomAddress sets CustomAddress field to given value.

### HasCustomAddress

`func (o *BuiltInRADIUSServerConfigRequestBody) HasCustomAddress() bool`

HasCustomAddress returns a boolean if a field has been set.

### GetEnable

`func (o *BuiltInRADIUSServerConfigRequestBody) GetEnable() bool`

GetEnable returns the Enable field if non-nil, zero value otherwise.

### GetEnableOk

`func (o *BuiltInRADIUSServerConfigRequestBody) GetEnableOk() (*bool, bool)`

GetEnableOk returns a tuple with the Enable field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnable

`func (o *BuiltInRADIUSServerConfigRequestBody) SetEnable(v bool)`

SetEnable sets Enable field to given value.


### GetLimitProxyState

`func (o *BuiltInRADIUSServerConfigRequestBody) GetLimitProxyState() bool`

GetLimitProxyState returns the LimitProxyState field if non-nil, zero value otherwise.

### GetLimitProxyStateOk

`func (o *BuiltInRADIUSServerConfigRequestBody) GetLimitProxyStateOk() (*bool, bool)`

GetLimitProxyStateOk returns a tuple with the LimitProxyState field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLimitProxyState

`func (o *BuiltInRADIUSServerConfigRequestBody) SetLimitProxyState(v bool)`

SetLimitProxyState sets LimitProxyState field to given value.

### HasLimitProxyState

`func (o *BuiltInRADIUSServerConfigRequestBody) HasLimitProxyState() bool`

HasLimitProxyState returns a boolean if a field has been set.

### GetRadiusServerCertificate

`func (o *BuiltInRADIUSServerConfigRequestBody) GetRadiusServerCertificate() RADIUSServerCertificateSetting`

GetRadiusServerCertificate returns the RadiusServerCertificate field if non-nil, zero value otherwise.

### GetRadiusServerCertificateOk

`func (o *BuiltInRADIUSServerConfigRequestBody) GetRadiusServerCertificateOk() (*RADIUSServerCertificateSetting, bool)`

GetRadiusServerCertificateOk returns a tuple with the RadiusServerCertificate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRadiusServerCertificate

`func (o *BuiltInRADIUSServerConfigRequestBody) SetRadiusServerCertificate(v RADIUSServerCertificateSetting)`

SetRadiusServerCertificate sets RadiusServerCertificate field to given value.

### HasRadiusServerCertificate

`func (o *BuiltInRADIUSServerConfigRequestBody) HasRadiusServerCertificate() bool`

HasRadiusServerCertificate returns a boolean if a field has been set.

### GetRequireMessageAuthenticator

`func (o *BuiltInRADIUSServerConfigRequestBody) GetRequireMessageAuthenticator() bool`

GetRequireMessageAuthenticator returns the RequireMessageAuthenticator field if non-nil, zero value otherwise.

### GetRequireMessageAuthenticatorOk

`func (o *BuiltInRADIUSServerConfigRequestBody) GetRequireMessageAuthenticatorOk() (*bool, bool)`

GetRequireMessageAuthenticatorOk returns a tuple with the RequireMessageAuthenticator field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRequireMessageAuthenticator

`func (o *BuiltInRADIUSServerConfigRequestBody) SetRequireMessageAuthenticator(v bool)`

SetRequireMessageAuthenticator sets RequireMessageAuthenticator field to given value.

### HasRequireMessageAuthenticator

`func (o *BuiltInRADIUSServerConfigRequestBody) HasRequireMessageAuthenticator() bool`

HasRequireMessageAuthenticator returns a boolean if a field has been set.

### GetSecret

`func (o *BuiltInRADIUSServerConfigRequestBody) GetSecret() string`

GetSecret returns the Secret field if non-nil, zero value otherwise.

### GetSecretOk

`func (o *BuiltInRADIUSServerConfigRequestBody) GetSecretOk() (*string, bool)`

GetSecretOk returns a tuple with the Secret field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSecret

`func (o *BuiltInRADIUSServerConfigRequestBody) SetSecret(v string)`

SetSecret sets Secret field to given value.


### GetServerAddressType

`func (o *BuiltInRADIUSServerConfigRequestBody) GetServerAddressType() int32`

GetServerAddressType returns the ServerAddressType field if non-nil, zero value otherwise.

### GetServerAddressTypeOk

`func (o *BuiltInRADIUSServerConfigRequestBody) GetServerAddressTypeOk() (*int32, bool)`

GetServerAddressTypeOk returns a tuple with the ServerAddressType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetServerAddressType

`func (o *BuiltInRADIUSServerConfigRequestBody) SetServerAddressType(v int32)`

SetServerAddressType sets ServerAddressType field to given value.


### GetTunnelReplyEnable

`func (o *BuiltInRADIUSServerConfigRequestBody) GetTunnelReplyEnable() bool`

GetTunnelReplyEnable returns the TunnelReplyEnable field if non-nil, zero value otherwise.

### GetTunnelReplyEnableOk

`func (o *BuiltInRADIUSServerConfigRequestBody) GetTunnelReplyEnableOk() (*bool, bool)`

GetTunnelReplyEnableOk returns a tuple with the TunnelReplyEnable field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTunnelReplyEnable

`func (o *BuiltInRADIUSServerConfigRequestBody) SetTunnelReplyEnable(v bool)`

SetTunnelReplyEnable sets TunnelReplyEnable field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


