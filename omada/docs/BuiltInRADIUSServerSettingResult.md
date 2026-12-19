# BuiltInRADIUSServerSettingResult

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AuthServerPort** | **int32** | Server port. | 
**CustomAddress** | Pointer to **string** | Customize server address, required when parameter [serverAddressType] is 1. | [optional] 
**Enable** | **bool** | Whether the Built-In RADIUS server is enabled. | 
**FailReason** | Pointer to **string** | Startup failed reason, required when parameter [status] is false. | [optional] 
**LimitProxyState** | Pointer to **bool** | Proxy-State parameter limit status | [optional] 
**RadiusServerCertificate** | Pointer to [**RADIUSServerCertificateSetting**](RADIUSServerCertificateSetting.md) | RADIUS server certificate | [optional] 
**RequireMessageAuthenticator** | Pointer to **bool** | Message-Authenticator parameter verification enable status | [optional] 
**Secret** | **string** | Server secrect. | 
**ServerAddressType** | **int32** | Built In RADIUS server address type, 0: Auto generated, 1: Custom | 
**Status** | Pointer to **bool** | Built-In RADIUS server real running status. | [optional] 
**TunnelReplyEnable** | **bool** | Whether the Tunneled Reply is enabled. | 

## Methods

### NewBuiltInRADIUSServerSettingResult

`func NewBuiltInRADIUSServerSettingResult(authServerPort int32, enable bool, secret string, serverAddressType int32, tunnelReplyEnable bool, ) *BuiltInRADIUSServerSettingResult`

NewBuiltInRADIUSServerSettingResult instantiates a new BuiltInRADIUSServerSettingResult object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewBuiltInRADIUSServerSettingResultWithDefaults

`func NewBuiltInRADIUSServerSettingResultWithDefaults() *BuiltInRADIUSServerSettingResult`

NewBuiltInRADIUSServerSettingResultWithDefaults instantiates a new BuiltInRADIUSServerSettingResult object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAuthServerPort

`func (o *BuiltInRADIUSServerSettingResult) GetAuthServerPort() int32`

GetAuthServerPort returns the AuthServerPort field if non-nil, zero value otherwise.

### GetAuthServerPortOk

`func (o *BuiltInRADIUSServerSettingResult) GetAuthServerPortOk() (*int32, bool)`

GetAuthServerPortOk returns a tuple with the AuthServerPort field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAuthServerPort

`func (o *BuiltInRADIUSServerSettingResult) SetAuthServerPort(v int32)`

SetAuthServerPort sets AuthServerPort field to given value.


### GetCustomAddress

`func (o *BuiltInRADIUSServerSettingResult) GetCustomAddress() string`

GetCustomAddress returns the CustomAddress field if non-nil, zero value otherwise.

### GetCustomAddressOk

`func (o *BuiltInRADIUSServerSettingResult) GetCustomAddressOk() (*string, bool)`

GetCustomAddressOk returns a tuple with the CustomAddress field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCustomAddress

`func (o *BuiltInRADIUSServerSettingResult) SetCustomAddress(v string)`

SetCustomAddress sets CustomAddress field to given value.

### HasCustomAddress

`func (o *BuiltInRADIUSServerSettingResult) HasCustomAddress() bool`

HasCustomAddress returns a boolean if a field has been set.

### GetEnable

`func (o *BuiltInRADIUSServerSettingResult) GetEnable() bool`

GetEnable returns the Enable field if non-nil, zero value otherwise.

### GetEnableOk

`func (o *BuiltInRADIUSServerSettingResult) GetEnableOk() (*bool, bool)`

GetEnableOk returns a tuple with the Enable field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnable

`func (o *BuiltInRADIUSServerSettingResult) SetEnable(v bool)`

SetEnable sets Enable field to given value.


### GetFailReason

`func (o *BuiltInRADIUSServerSettingResult) GetFailReason() string`

GetFailReason returns the FailReason field if non-nil, zero value otherwise.

### GetFailReasonOk

`func (o *BuiltInRADIUSServerSettingResult) GetFailReasonOk() (*string, bool)`

GetFailReasonOk returns a tuple with the FailReason field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFailReason

`func (o *BuiltInRADIUSServerSettingResult) SetFailReason(v string)`

SetFailReason sets FailReason field to given value.

### HasFailReason

`func (o *BuiltInRADIUSServerSettingResult) HasFailReason() bool`

HasFailReason returns a boolean if a field has been set.

### GetLimitProxyState

`func (o *BuiltInRADIUSServerSettingResult) GetLimitProxyState() bool`

GetLimitProxyState returns the LimitProxyState field if non-nil, zero value otherwise.

### GetLimitProxyStateOk

`func (o *BuiltInRADIUSServerSettingResult) GetLimitProxyStateOk() (*bool, bool)`

GetLimitProxyStateOk returns a tuple with the LimitProxyState field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLimitProxyState

`func (o *BuiltInRADIUSServerSettingResult) SetLimitProxyState(v bool)`

SetLimitProxyState sets LimitProxyState field to given value.

### HasLimitProxyState

`func (o *BuiltInRADIUSServerSettingResult) HasLimitProxyState() bool`

HasLimitProxyState returns a boolean if a field has been set.

### GetRadiusServerCertificate

`func (o *BuiltInRADIUSServerSettingResult) GetRadiusServerCertificate() RADIUSServerCertificateSetting`

GetRadiusServerCertificate returns the RadiusServerCertificate field if non-nil, zero value otherwise.

### GetRadiusServerCertificateOk

`func (o *BuiltInRADIUSServerSettingResult) GetRadiusServerCertificateOk() (*RADIUSServerCertificateSetting, bool)`

GetRadiusServerCertificateOk returns a tuple with the RadiusServerCertificate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRadiusServerCertificate

`func (o *BuiltInRADIUSServerSettingResult) SetRadiusServerCertificate(v RADIUSServerCertificateSetting)`

SetRadiusServerCertificate sets RadiusServerCertificate field to given value.

### HasRadiusServerCertificate

`func (o *BuiltInRADIUSServerSettingResult) HasRadiusServerCertificate() bool`

HasRadiusServerCertificate returns a boolean if a field has been set.

### GetRequireMessageAuthenticator

`func (o *BuiltInRADIUSServerSettingResult) GetRequireMessageAuthenticator() bool`

GetRequireMessageAuthenticator returns the RequireMessageAuthenticator field if non-nil, zero value otherwise.

### GetRequireMessageAuthenticatorOk

`func (o *BuiltInRADIUSServerSettingResult) GetRequireMessageAuthenticatorOk() (*bool, bool)`

GetRequireMessageAuthenticatorOk returns a tuple with the RequireMessageAuthenticator field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRequireMessageAuthenticator

`func (o *BuiltInRADIUSServerSettingResult) SetRequireMessageAuthenticator(v bool)`

SetRequireMessageAuthenticator sets RequireMessageAuthenticator field to given value.

### HasRequireMessageAuthenticator

`func (o *BuiltInRADIUSServerSettingResult) HasRequireMessageAuthenticator() bool`

HasRequireMessageAuthenticator returns a boolean if a field has been set.

### GetSecret

`func (o *BuiltInRADIUSServerSettingResult) GetSecret() string`

GetSecret returns the Secret field if non-nil, zero value otherwise.

### GetSecretOk

`func (o *BuiltInRADIUSServerSettingResult) GetSecretOk() (*string, bool)`

GetSecretOk returns a tuple with the Secret field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSecret

`func (o *BuiltInRADIUSServerSettingResult) SetSecret(v string)`

SetSecret sets Secret field to given value.


### GetServerAddressType

`func (o *BuiltInRADIUSServerSettingResult) GetServerAddressType() int32`

GetServerAddressType returns the ServerAddressType field if non-nil, zero value otherwise.

### GetServerAddressTypeOk

`func (o *BuiltInRADIUSServerSettingResult) GetServerAddressTypeOk() (*int32, bool)`

GetServerAddressTypeOk returns a tuple with the ServerAddressType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetServerAddressType

`func (o *BuiltInRADIUSServerSettingResult) SetServerAddressType(v int32)`

SetServerAddressType sets ServerAddressType field to given value.


### GetStatus

`func (o *BuiltInRADIUSServerSettingResult) GetStatus() bool`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *BuiltInRADIUSServerSettingResult) GetStatusOk() (*bool, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *BuiltInRADIUSServerSettingResult) SetStatus(v bool)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *BuiltInRADIUSServerSettingResult) HasStatus() bool`

HasStatus returns a boolean if a field has been set.

### GetTunnelReplyEnable

`func (o *BuiltInRADIUSServerSettingResult) GetTunnelReplyEnable() bool`

GetTunnelReplyEnable returns the TunnelReplyEnable field if non-nil, zero value otherwise.

### GetTunnelReplyEnableOk

`func (o *BuiltInRADIUSServerSettingResult) GetTunnelReplyEnableOk() (*bool, bool)`

GetTunnelReplyEnableOk returns a tuple with the TunnelReplyEnable field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTunnelReplyEnable

`func (o *BuiltInRADIUSServerSettingResult) SetTunnelReplyEnable(v bool)`

SetTunnelReplyEnable sets TunnelReplyEnable field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


