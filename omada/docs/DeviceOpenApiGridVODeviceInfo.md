# DeviceOpenApiGridVODeviceInfo

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CurrentPage** | Pointer to **int32** | Current page number. | [optional] 
**CurrentSize** | Pointer to **int32** | Number of entries per page. | [optional] 
**Data** | Pointer to [**[]DeviceInfo**](DeviceInfo.md) | Items on the current page. | [optional] 
**NetworkAdoptableDeviceNum** | Pointer to **int32** |  | [optional] 
**NetworkMaxDeviceNum** | Pointer to **int32** |  | [optional] 
**TotalRows** | Pointer to **int64** | Total rows of all items. | [optional] 

## Methods

### NewDeviceOpenApiGridVODeviceInfo

`func NewDeviceOpenApiGridVODeviceInfo() *DeviceOpenApiGridVODeviceInfo`

NewDeviceOpenApiGridVODeviceInfo instantiates a new DeviceOpenApiGridVODeviceInfo object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDeviceOpenApiGridVODeviceInfoWithDefaults

`func NewDeviceOpenApiGridVODeviceInfoWithDefaults() *DeviceOpenApiGridVODeviceInfo`

NewDeviceOpenApiGridVODeviceInfoWithDefaults instantiates a new DeviceOpenApiGridVODeviceInfo object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCurrentPage

`func (o *DeviceOpenApiGridVODeviceInfo) GetCurrentPage() int32`

GetCurrentPage returns the CurrentPage field if non-nil, zero value otherwise.

### GetCurrentPageOk

`func (o *DeviceOpenApiGridVODeviceInfo) GetCurrentPageOk() (*int32, bool)`

GetCurrentPageOk returns a tuple with the CurrentPage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCurrentPage

`func (o *DeviceOpenApiGridVODeviceInfo) SetCurrentPage(v int32)`

SetCurrentPage sets CurrentPage field to given value.

### HasCurrentPage

`func (o *DeviceOpenApiGridVODeviceInfo) HasCurrentPage() bool`

HasCurrentPage returns a boolean if a field has been set.

### GetCurrentSize

`func (o *DeviceOpenApiGridVODeviceInfo) GetCurrentSize() int32`

GetCurrentSize returns the CurrentSize field if non-nil, zero value otherwise.

### GetCurrentSizeOk

`func (o *DeviceOpenApiGridVODeviceInfo) GetCurrentSizeOk() (*int32, bool)`

GetCurrentSizeOk returns a tuple with the CurrentSize field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCurrentSize

`func (o *DeviceOpenApiGridVODeviceInfo) SetCurrentSize(v int32)`

SetCurrentSize sets CurrentSize field to given value.

### HasCurrentSize

`func (o *DeviceOpenApiGridVODeviceInfo) HasCurrentSize() bool`

HasCurrentSize returns a boolean if a field has been set.

### GetData

`func (o *DeviceOpenApiGridVODeviceInfo) GetData() []DeviceInfo`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *DeviceOpenApiGridVODeviceInfo) GetDataOk() (*[]DeviceInfo, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *DeviceOpenApiGridVODeviceInfo) SetData(v []DeviceInfo)`

SetData sets Data field to given value.

### HasData

`func (o *DeviceOpenApiGridVODeviceInfo) HasData() bool`

HasData returns a boolean if a field has been set.

### GetNetworkAdoptableDeviceNum

`func (o *DeviceOpenApiGridVODeviceInfo) GetNetworkAdoptableDeviceNum() int32`

GetNetworkAdoptableDeviceNum returns the NetworkAdoptableDeviceNum field if non-nil, zero value otherwise.

### GetNetworkAdoptableDeviceNumOk

`func (o *DeviceOpenApiGridVODeviceInfo) GetNetworkAdoptableDeviceNumOk() (*int32, bool)`

GetNetworkAdoptableDeviceNumOk returns a tuple with the NetworkAdoptableDeviceNum field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNetworkAdoptableDeviceNum

`func (o *DeviceOpenApiGridVODeviceInfo) SetNetworkAdoptableDeviceNum(v int32)`

SetNetworkAdoptableDeviceNum sets NetworkAdoptableDeviceNum field to given value.

### HasNetworkAdoptableDeviceNum

`func (o *DeviceOpenApiGridVODeviceInfo) HasNetworkAdoptableDeviceNum() bool`

HasNetworkAdoptableDeviceNum returns a boolean if a field has been set.

### GetNetworkMaxDeviceNum

`func (o *DeviceOpenApiGridVODeviceInfo) GetNetworkMaxDeviceNum() int32`

GetNetworkMaxDeviceNum returns the NetworkMaxDeviceNum field if non-nil, zero value otherwise.

### GetNetworkMaxDeviceNumOk

`func (o *DeviceOpenApiGridVODeviceInfo) GetNetworkMaxDeviceNumOk() (*int32, bool)`

GetNetworkMaxDeviceNumOk returns a tuple with the NetworkMaxDeviceNum field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNetworkMaxDeviceNum

`func (o *DeviceOpenApiGridVODeviceInfo) SetNetworkMaxDeviceNum(v int32)`

SetNetworkMaxDeviceNum sets NetworkMaxDeviceNum field to given value.

### HasNetworkMaxDeviceNum

`func (o *DeviceOpenApiGridVODeviceInfo) HasNetworkMaxDeviceNum() bool`

HasNetworkMaxDeviceNum returns a boolean if a field has been set.

### GetTotalRows

`func (o *DeviceOpenApiGridVODeviceInfo) GetTotalRows() int64`

GetTotalRows returns the TotalRows field if non-nil, zero value otherwise.

### GetTotalRowsOk

`func (o *DeviceOpenApiGridVODeviceInfo) GetTotalRowsOk() (*int64, bool)`

GetTotalRowsOk returns a tuple with the TotalRows field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalRows

`func (o *DeviceOpenApiGridVODeviceInfo) SetTotalRows(v int64)`

SetTotalRows sets TotalRows field to given value.

### HasTotalRows

`func (o *DeviceOpenApiGridVODeviceInfo) HasTotalRows() bool`

HasTotalRows returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


