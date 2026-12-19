# DeviceColumnsFilterStatVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ColumnFilterStatList** | Pointer to [**[]ColumnFilterStatVO**](ColumnFilterStatVO.md) | List of filter options and their device counts under this column. | [optional] 
**DeviceColumnName** | Pointer to **string** | Device list column name that this filter statistic belongs to. | [optional] 

## Methods

### NewDeviceColumnsFilterStatVO

`func NewDeviceColumnsFilterStatVO() *DeviceColumnsFilterStatVO`

NewDeviceColumnsFilterStatVO instantiates a new DeviceColumnsFilterStatVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDeviceColumnsFilterStatVOWithDefaults

`func NewDeviceColumnsFilterStatVOWithDefaults() *DeviceColumnsFilterStatVO`

NewDeviceColumnsFilterStatVOWithDefaults instantiates a new DeviceColumnsFilterStatVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetColumnFilterStatList

`func (o *DeviceColumnsFilterStatVO) GetColumnFilterStatList() []ColumnFilterStatVO`

GetColumnFilterStatList returns the ColumnFilterStatList field if non-nil, zero value otherwise.

### GetColumnFilterStatListOk

`func (o *DeviceColumnsFilterStatVO) GetColumnFilterStatListOk() (*[]ColumnFilterStatVO, bool)`

GetColumnFilterStatListOk returns a tuple with the ColumnFilterStatList field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetColumnFilterStatList

`func (o *DeviceColumnsFilterStatVO) SetColumnFilterStatList(v []ColumnFilterStatVO)`

SetColumnFilterStatList sets ColumnFilterStatList field to given value.

### HasColumnFilterStatList

`func (o *DeviceColumnsFilterStatVO) HasColumnFilterStatList() bool`

HasColumnFilterStatList returns a boolean if a field has been set.

### GetDeviceColumnName

`func (o *DeviceColumnsFilterStatVO) GetDeviceColumnName() string`

GetDeviceColumnName returns the DeviceColumnName field if non-nil, zero value otherwise.

### GetDeviceColumnNameOk

`func (o *DeviceColumnsFilterStatVO) GetDeviceColumnNameOk() (*string, bool)`

GetDeviceColumnNameOk returns a tuple with the DeviceColumnName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDeviceColumnName

`func (o *DeviceColumnsFilterStatVO) SetDeviceColumnName(v string)`

SetDeviceColumnName sets DeviceColumnName field to given value.

### HasDeviceColumnName

`func (o *DeviceColumnsFilterStatVO) HasDeviceColumnName() bool`

HasDeviceColumnName returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


