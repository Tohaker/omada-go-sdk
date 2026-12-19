# ColumnFilterStatVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**DeviceCount** | Pointer to **int32** | Number of devices that match this filter option. | [optional] 
**FilterId** | Pointer to **string** | Filter identity of the column filter option, used together with filterName for columns such as site, WLAN, MLAG, stack and customer. | [optional] 
**FilterName** | Pointer to **map[string]interface{}** | Filter display name of the column filter option. Its type depends on the column: device type returns an integer type code, other columns return a string. | [optional] 

## Methods

### NewColumnFilterStatVO

`func NewColumnFilterStatVO() *ColumnFilterStatVO`

NewColumnFilterStatVO instantiates a new ColumnFilterStatVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewColumnFilterStatVOWithDefaults

`func NewColumnFilterStatVOWithDefaults() *ColumnFilterStatVO`

NewColumnFilterStatVOWithDefaults instantiates a new ColumnFilterStatVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDeviceCount

`func (o *ColumnFilterStatVO) GetDeviceCount() int32`

GetDeviceCount returns the DeviceCount field if non-nil, zero value otherwise.

### GetDeviceCountOk

`func (o *ColumnFilterStatVO) GetDeviceCountOk() (*int32, bool)`

GetDeviceCountOk returns a tuple with the DeviceCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDeviceCount

`func (o *ColumnFilterStatVO) SetDeviceCount(v int32)`

SetDeviceCount sets DeviceCount field to given value.

### HasDeviceCount

`func (o *ColumnFilterStatVO) HasDeviceCount() bool`

HasDeviceCount returns a boolean if a field has been set.

### GetFilterId

`func (o *ColumnFilterStatVO) GetFilterId() string`

GetFilterId returns the FilterId field if non-nil, zero value otherwise.

### GetFilterIdOk

`func (o *ColumnFilterStatVO) GetFilterIdOk() (*string, bool)`

GetFilterIdOk returns a tuple with the FilterId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFilterId

`func (o *ColumnFilterStatVO) SetFilterId(v string)`

SetFilterId sets FilterId field to given value.

### HasFilterId

`func (o *ColumnFilterStatVO) HasFilterId() bool`

HasFilterId returns a boolean if a field has been set.

### GetFilterName

`func (o *ColumnFilterStatVO) GetFilterName() map[string]interface{}`

GetFilterName returns the FilterName field if non-nil, zero value otherwise.

### GetFilterNameOk

`func (o *ColumnFilterStatVO) GetFilterNameOk() (*map[string]interface{}, bool)`

GetFilterNameOk returns a tuple with the FilterName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFilterName

`func (o *ColumnFilterStatVO) SetFilterName(v map[string]interface{})`

SetFilterName sets FilterName field to given value.

### HasFilterName

`func (o *ColumnFilterStatVO) HasFilterName() bool`

HasFilterName returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


