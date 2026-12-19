# RadiusProxyServerSettingResult

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Enable** | **bool** | Whether the RADIUS proxy server is enabled. | 
**FailReason** | Pointer to **string** | Startup failed reason, required when parameter [status] is false. | [optional] 
**LimitProxyState** | Pointer to **bool** | Proxy-State parameter limit status | [optional] 
**Port** | **int32** | Server port. | 
**RequireMessageAuthenticator** | Pointer to **bool** | Message-Authenticator parameter verification enable status | [optional] 
**Status** | Pointer to **bool** | RADIUS proxy server real running status. | [optional] 

## Methods

### NewRadiusProxyServerSettingResult

`func NewRadiusProxyServerSettingResult(enable bool, port int32, ) *RadiusProxyServerSettingResult`

NewRadiusProxyServerSettingResult instantiates a new RadiusProxyServerSettingResult object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewRadiusProxyServerSettingResultWithDefaults

`func NewRadiusProxyServerSettingResultWithDefaults() *RadiusProxyServerSettingResult`

NewRadiusProxyServerSettingResultWithDefaults instantiates a new RadiusProxyServerSettingResult object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetEnable

`func (o *RadiusProxyServerSettingResult) GetEnable() bool`

GetEnable returns the Enable field if non-nil, zero value otherwise.

### GetEnableOk

`func (o *RadiusProxyServerSettingResult) GetEnableOk() (*bool, bool)`

GetEnableOk returns a tuple with the Enable field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnable

`func (o *RadiusProxyServerSettingResult) SetEnable(v bool)`

SetEnable sets Enable field to given value.


### GetFailReason

`func (o *RadiusProxyServerSettingResult) GetFailReason() string`

GetFailReason returns the FailReason field if non-nil, zero value otherwise.

### GetFailReasonOk

`func (o *RadiusProxyServerSettingResult) GetFailReasonOk() (*string, bool)`

GetFailReasonOk returns a tuple with the FailReason field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFailReason

`func (o *RadiusProxyServerSettingResult) SetFailReason(v string)`

SetFailReason sets FailReason field to given value.

### HasFailReason

`func (o *RadiusProxyServerSettingResult) HasFailReason() bool`

HasFailReason returns a boolean if a field has been set.

### GetLimitProxyState

`func (o *RadiusProxyServerSettingResult) GetLimitProxyState() bool`

GetLimitProxyState returns the LimitProxyState field if non-nil, zero value otherwise.

### GetLimitProxyStateOk

`func (o *RadiusProxyServerSettingResult) GetLimitProxyStateOk() (*bool, bool)`

GetLimitProxyStateOk returns a tuple with the LimitProxyState field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLimitProxyState

`func (o *RadiusProxyServerSettingResult) SetLimitProxyState(v bool)`

SetLimitProxyState sets LimitProxyState field to given value.

### HasLimitProxyState

`func (o *RadiusProxyServerSettingResult) HasLimitProxyState() bool`

HasLimitProxyState returns a boolean if a field has been set.

### GetPort

`func (o *RadiusProxyServerSettingResult) GetPort() int32`

GetPort returns the Port field if non-nil, zero value otherwise.

### GetPortOk

`func (o *RadiusProxyServerSettingResult) GetPortOk() (*int32, bool)`

GetPortOk returns a tuple with the Port field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPort

`func (o *RadiusProxyServerSettingResult) SetPort(v int32)`

SetPort sets Port field to given value.


### GetRequireMessageAuthenticator

`func (o *RadiusProxyServerSettingResult) GetRequireMessageAuthenticator() bool`

GetRequireMessageAuthenticator returns the RequireMessageAuthenticator field if non-nil, zero value otherwise.

### GetRequireMessageAuthenticatorOk

`func (o *RadiusProxyServerSettingResult) GetRequireMessageAuthenticatorOk() (*bool, bool)`

GetRequireMessageAuthenticatorOk returns a tuple with the RequireMessageAuthenticator field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRequireMessageAuthenticator

`func (o *RadiusProxyServerSettingResult) SetRequireMessageAuthenticator(v bool)`

SetRequireMessageAuthenticator sets RequireMessageAuthenticator field to given value.

### HasRequireMessageAuthenticator

`func (o *RadiusProxyServerSettingResult) HasRequireMessageAuthenticator() bool`

HasRequireMessageAuthenticator returns a boolean if a field has been set.

### GetStatus

`func (o *RadiusProxyServerSettingResult) GetStatus() bool`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *RadiusProxyServerSettingResult) GetStatusOk() (*bool, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *RadiusProxyServerSettingResult) SetStatus(v bool)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *RadiusProxyServerSettingResult) HasStatus() bool`

HasStatus returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


