# RadiusProxyServerSettingRequestBody

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Enable** | **bool** | Whether the RADIUS proxy server is enabled. | 
**LimitProxyState** | Pointer to **bool** | Proxy-State parameter limit status | [optional] 
**Port** | **int32** | Server port. | 
**RequireMessageAuthenticator** | Pointer to **bool** | Message-Authenticator parameter verification enable status | [optional] 

## Methods

### NewRadiusProxyServerSettingRequestBody

`func NewRadiusProxyServerSettingRequestBody(enable bool, port int32, ) *RadiusProxyServerSettingRequestBody`

NewRadiusProxyServerSettingRequestBody instantiates a new RadiusProxyServerSettingRequestBody object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewRadiusProxyServerSettingRequestBodyWithDefaults

`func NewRadiusProxyServerSettingRequestBodyWithDefaults() *RadiusProxyServerSettingRequestBody`

NewRadiusProxyServerSettingRequestBodyWithDefaults instantiates a new RadiusProxyServerSettingRequestBody object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetEnable

`func (o *RadiusProxyServerSettingRequestBody) GetEnable() bool`

GetEnable returns the Enable field if non-nil, zero value otherwise.

### GetEnableOk

`func (o *RadiusProxyServerSettingRequestBody) GetEnableOk() (*bool, bool)`

GetEnableOk returns a tuple with the Enable field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnable

`func (o *RadiusProxyServerSettingRequestBody) SetEnable(v bool)`

SetEnable sets Enable field to given value.


### GetLimitProxyState

`func (o *RadiusProxyServerSettingRequestBody) GetLimitProxyState() bool`

GetLimitProxyState returns the LimitProxyState field if non-nil, zero value otherwise.

### GetLimitProxyStateOk

`func (o *RadiusProxyServerSettingRequestBody) GetLimitProxyStateOk() (*bool, bool)`

GetLimitProxyStateOk returns a tuple with the LimitProxyState field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLimitProxyState

`func (o *RadiusProxyServerSettingRequestBody) SetLimitProxyState(v bool)`

SetLimitProxyState sets LimitProxyState field to given value.

### HasLimitProxyState

`func (o *RadiusProxyServerSettingRequestBody) HasLimitProxyState() bool`

HasLimitProxyState returns a boolean if a field has been set.

### GetPort

`func (o *RadiusProxyServerSettingRequestBody) GetPort() int32`

GetPort returns the Port field if non-nil, zero value otherwise.

### GetPortOk

`func (o *RadiusProxyServerSettingRequestBody) GetPortOk() (*int32, bool)`

GetPortOk returns a tuple with the Port field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPort

`func (o *RadiusProxyServerSettingRequestBody) SetPort(v int32)`

SetPort sets Port field to given value.


### GetRequireMessageAuthenticator

`func (o *RadiusProxyServerSettingRequestBody) GetRequireMessageAuthenticator() bool`

GetRequireMessageAuthenticator returns the RequireMessageAuthenticator field if non-nil, zero value otherwise.

### GetRequireMessageAuthenticatorOk

`func (o *RadiusProxyServerSettingRequestBody) GetRequireMessageAuthenticatorOk() (*bool, bool)`

GetRequireMessageAuthenticatorOk returns a tuple with the RequireMessageAuthenticator field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRequireMessageAuthenticator

`func (o *RadiusProxyServerSettingRequestBody) SetRequireMessageAuthenticator(v bool)`

SetRequireMessageAuthenticator sets RequireMessageAuthenticator field to given value.

### HasRequireMessageAuthenticator

`func (o *RadiusProxyServerSettingRequestBody) HasRequireMessageAuthenticator() bool`

HasRequireMessageAuthenticator returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


