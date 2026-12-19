# ForgetResultVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ForgetId** | Pointer to **string** | Forget operation ID, used for tracking batch forget operation status | [optional] 
**Macs** | Pointer to **[]string** | List of MAC addresses of the devices to be forgotten | [optional] 
**OmadacId** | Pointer to **string** | Omada ID | [optional] 

## Methods

### NewForgetResultVO

`func NewForgetResultVO() *ForgetResultVO`

NewForgetResultVO instantiates a new ForgetResultVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewForgetResultVOWithDefaults

`func NewForgetResultVOWithDefaults() *ForgetResultVO`

NewForgetResultVOWithDefaults instantiates a new ForgetResultVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetForgetId

`func (o *ForgetResultVO) GetForgetId() string`

GetForgetId returns the ForgetId field if non-nil, zero value otherwise.

### GetForgetIdOk

`func (o *ForgetResultVO) GetForgetIdOk() (*string, bool)`

GetForgetIdOk returns a tuple with the ForgetId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetForgetId

`func (o *ForgetResultVO) SetForgetId(v string)`

SetForgetId sets ForgetId field to given value.

### HasForgetId

`func (o *ForgetResultVO) HasForgetId() bool`

HasForgetId returns a boolean if a field has been set.

### GetMacs

`func (o *ForgetResultVO) GetMacs() []string`

GetMacs returns the Macs field if non-nil, zero value otherwise.

### GetMacsOk

`func (o *ForgetResultVO) GetMacsOk() (*[]string, bool)`

GetMacsOk returns a tuple with the Macs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMacs

`func (o *ForgetResultVO) SetMacs(v []string)`

SetMacs sets Macs field to given value.

### HasMacs

`func (o *ForgetResultVO) HasMacs() bool`

HasMacs returns a boolean if a field has been set.

### GetOmadacId

`func (o *ForgetResultVO) GetOmadacId() string`

GetOmadacId returns the OmadacId field if non-nil, zero value otherwise.

### GetOmadacIdOk

`func (o *ForgetResultVO) GetOmadacIdOk() (*string, bool)`

GetOmadacIdOk returns a tuple with the OmadacId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOmadacId

`func (o *ForgetResultVO) SetOmadacId(v string)`

SetOmadacId sets OmadacId field to given value.

### HasOmadacId

`func (o *ForgetResultVO) HasOmadacId() bool`

HasOmadacId returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


