# ApGroupDetailOpenApiVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ApGroups** | Pointer to [**[]ApGroupDetailVO**](ApGroupDetailVO.md) | List of AP group details. | [optional] 
**MaxSsids2G** | Pointer to **int32** | 2G radio max SSID number in group | [optional] 
**MaxSsids5G** | Pointer to **int32** | 5G radio max SSID number in group | [optional] 
**MaxSsids6G** | Pointer to **int32** | 6G radio max SSID number in group | [optional] 
**MaxSsidsMlo** | Pointer to **int32** | Max MLO SSID number in group | [optional] 

## Methods

### NewApGroupDetailOpenApiVO

`func NewApGroupDetailOpenApiVO() *ApGroupDetailOpenApiVO`

NewApGroupDetailOpenApiVO instantiates a new ApGroupDetailOpenApiVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewApGroupDetailOpenApiVOWithDefaults

`func NewApGroupDetailOpenApiVOWithDefaults() *ApGroupDetailOpenApiVO`

NewApGroupDetailOpenApiVOWithDefaults instantiates a new ApGroupDetailOpenApiVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetApGroups

`func (o *ApGroupDetailOpenApiVO) GetApGroups() []ApGroupDetailVO`

GetApGroups returns the ApGroups field if non-nil, zero value otherwise.

### GetApGroupsOk

`func (o *ApGroupDetailOpenApiVO) GetApGroupsOk() (*[]ApGroupDetailVO, bool)`

GetApGroupsOk returns a tuple with the ApGroups field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetApGroups

`func (o *ApGroupDetailOpenApiVO) SetApGroups(v []ApGroupDetailVO)`

SetApGroups sets ApGroups field to given value.

### HasApGroups

`func (o *ApGroupDetailOpenApiVO) HasApGroups() bool`

HasApGroups returns a boolean if a field has been set.

### GetMaxSsids2G

`func (o *ApGroupDetailOpenApiVO) GetMaxSsids2G() int32`

GetMaxSsids2G returns the MaxSsids2G field if non-nil, zero value otherwise.

### GetMaxSsids2GOk

`func (o *ApGroupDetailOpenApiVO) GetMaxSsids2GOk() (*int32, bool)`

GetMaxSsids2GOk returns a tuple with the MaxSsids2G field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMaxSsids2G

`func (o *ApGroupDetailOpenApiVO) SetMaxSsids2G(v int32)`

SetMaxSsids2G sets MaxSsids2G field to given value.

### HasMaxSsids2G

`func (o *ApGroupDetailOpenApiVO) HasMaxSsids2G() bool`

HasMaxSsids2G returns a boolean if a field has been set.

### GetMaxSsids5G

`func (o *ApGroupDetailOpenApiVO) GetMaxSsids5G() int32`

GetMaxSsids5G returns the MaxSsids5G field if non-nil, zero value otherwise.

### GetMaxSsids5GOk

`func (o *ApGroupDetailOpenApiVO) GetMaxSsids5GOk() (*int32, bool)`

GetMaxSsids5GOk returns a tuple with the MaxSsids5G field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMaxSsids5G

`func (o *ApGroupDetailOpenApiVO) SetMaxSsids5G(v int32)`

SetMaxSsids5G sets MaxSsids5G field to given value.

### HasMaxSsids5G

`func (o *ApGroupDetailOpenApiVO) HasMaxSsids5G() bool`

HasMaxSsids5G returns a boolean if a field has been set.

### GetMaxSsids6G

`func (o *ApGroupDetailOpenApiVO) GetMaxSsids6G() int32`

GetMaxSsids6G returns the MaxSsids6G field if non-nil, zero value otherwise.

### GetMaxSsids6GOk

`func (o *ApGroupDetailOpenApiVO) GetMaxSsids6GOk() (*int32, bool)`

GetMaxSsids6GOk returns a tuple with the MaxSsids6G field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMaxSsids6G

`func (o *ApGroupDetailOpenApiVO) SetMaxSsids6G(v int32)`

SetMaxSsids6G sets MaxSsids6G field to given value.

### HasMaxSsids6G

`func (o *ApGroupDetailOpenApiVO) HasMaxSsids6G() bool`

HasMaxSsids6G returns a boolean if a field has been set.

### GetMaxSsidsMlo

`func (o *ApGroupDetailOpenApiVO) GetMaxSsidsMlo() int32`

GetMaxSsidsMlo returns the MaxSsidsMlo field if non-nil, zero value otherwise.

### GetMaxSsidsMloOk

`func (o *ApGroupDetailOpenApiVO) GetMaxSsidsMloOk() (*int32, bool)`

GetMaxSsidsMloOk returns a tuple with the MaxSsidsMlo field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMaxSsidsMlo

`func (o *ApGroupDetailOpenApiVO) SetMaxSsidsMlo(v int32)`

SetMaxSsidsMlo sets MaxSsidsMlo field to given value.

### HasMaxSsidsMlo

`func (o *ApGroupDetailOpenApiVO) HasMaxSsidsMlo() bool`

HasMaxSsidsMlo returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


