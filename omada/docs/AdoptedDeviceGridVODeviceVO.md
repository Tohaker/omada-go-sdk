# AdoptedDeviceGridVODeviceVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CurrentPage** | Pointer to **int32** | Current page number. | [optional] 
**CurrentSize** | Pointer to **int32** | Number of entries per page. | [optional] 
**Data** | Pointer to [**[]DeviceVO**](DeviceVO.md) | Items on the current page. | [optional] 
**MlagData** | Pointer to [**[]OswMlagDataVODeviceVO**](OswMlagDataVODeviceVO.md) | MLAG groups and their member devices. | [optional] 
**P2pGroupTotalRows** | Pointer to **int64** | Total number of devices in all P2P groups. | [optional] 
**StackData** | Pointer to [**[]OswStackDataVODeviceVO**](OswStackDataVODeviceVO.md) | Stack groups and their member devices. | [optional] 
**TotalRows** | Pointer to **int64** | Total rows of all items. | [optional] 

## Methods

### NewAdoptedDeviceGridVODeviceVO

`func NewAdoptedDeviceGridVODeviceVO() *AdoptedDeviceGridVODeviceVO`

NewAdoptedDeviceGridVODeviceVO instantiates a new AdoptedDeviceGridVODeviceVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAdoptedDeviceGridVODeviceVOWithDefaults

`func NewAdoptedDeviceGridVODeviceVOWithDefaults() *AdoptedDeviceGridVODeviceVO`

NewAdoptedDeviceGridVODeviceVOWithDefaults instantiates a new AdoptedDeviceGridVODeviceVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCurrentPage

`func (o *AdoptedDeviceGridVODeviceVO) GetCurrentPage() int32`

GetCurrentPage returns the CurrentPage field if non-nil, zero value otherwise.

### GetCurrentPageOk

`func (o *AdoptedDeviceGridVODeviceVO) GetCurrentPageOk() (*int32, bool)`

GetCurrentPageOk returns a tuple with the CurrentPage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCurrentPage

`func (o *AdoptedDeviceGridVODeviceVO) SetCurrentPage(v int32)`

SetCurrentPage sets CurrentPage field to given value.

### HasCurrentPage

`func (o *AdoptedDeviceGridVODeviceVO) HasCurrentPage() bool`

HasCurrentPage returns a boolean if a field has been set.

### GetCurrentSize

`func (o *AdoptedDeviceGridVODeviceVO) GetCurrentSize() int32`

GetCurrentSize returns the CurrentSize field if non-nil, zero value otherwise.

### GetCurrentSizeOk

`func (o *AdoptedDeviceGridVODeviceVO) GetCurrentSizeOk() (*int32, bool)`

GetCurrentSizeOk returns a tuple with the CurrentSize field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCurrentSize

`func (o *AdoptedDeviceGridVODeviceVO) SetCurrentSize(v int32)`

SetCurrentSize sets CurrentSize field to given value.

### HasCurrentSize

`func (o *AdoptedDeviceGridVODeviceVO) HasCurrentSize() bool`

HasCurrentSize returns a boolean if a field has been set.

### GetData

`func (o *AdoptedDeviceGridVODeviceVO) GetData() []DeviceVO`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *AdoptedDeviceGridVODeviceVO) GetDataOk() (*[]DeviceVO, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *AdoptedDeviceGridVODeviceVO) SetData(v []DeviceVO)`

SetData sets Data field to given value.

### HasData

`func (o *AdoptedDeviceGridVODeviceVO) HasData() bool`

HasData returns a boolean if a field has been set.

### GetMlagData

`func (o *AdoptedDeviceGridVODeviceVO) GetMlagData() []OswMlagDataVODeviceVO`

GetMlagData returns the MlagData field if non-nil, zero value otherwise.

### GetMlagDataOk

`func (o *AdoptedDeviceGridVODeviceVO) GetMlagDataOk() (*[]OswMlagDataVODeviceVO, bool)`

GetMlagDataOk returns a tuple with the MlagData field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMlagData

`func (o *AdoptedDeviceGridVODeviceVO) SetMlagData(v []OswMlagDataVODeviceVO)`

SetMlagData sets MlagData field to given value.

### HasMlagData

`func (o *AdoptedDeviceGridVODeviceVO) HasMlagData() bool`

HasMlagData returns a boolean if a field has been set.

### GetP2pGroupTotalRows

`func (o *AdoptedDeviceGridVODeviceVO) GetP2pGroupTotalRows() int64`

GetP2pGroupTotalRows returns the P2pGroupTotalRows field if non-nil, zero value otherwise.

### GetP2pGroupTotalRowsOk

`func (o *AdoptedDeviceGridVODeviceVO) GetP2pGroupTotalRowsOk() (*int64, bool)`

GetP2pGroupTotalRowsOk returns a tuple with the P2pGroupTotalRows field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetP2pGroupTotalRows

`func (o *AdoptedDeviceGridVODeviceVO) SetP2pGroupTotalRows(v int64)`

SetP2pGroupTotalRows sets P2pGroupTotalRows field to given value.

### HasP2pGroupTotalRows

`func (o *AdoptedDeviceGridVODeviceVO) HasP2pGroupTotalRows() bool`

HasP2pGroupTotalRows returns a boolean if a field has been set.

### GetStackData

`func (o *AdoptedDeviceGridVODeviceVO) GetStackData() []OswStackDataVODeviceVO`

GetStackData returns the StackData field if non-nil, zero value otherwise.

### GetStackDataOk

`func (o *AdoptedDeviceGridVODeviceVO) GetStackDataOk() (*[]OswStackDataVODeviceVO, bool)`

GetStackDataOk returns a tuple with the StackData field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStackData

`func (o *AdoptedDeviceGridVODeviceVO) SetStackData(v []OswStackDataVODeviceVO)`

SetStackData sets StackData field to given value.

### HasStackData

`func (o *AdoptedDeviceGridVODeviceVO) HasStackData() bool`

HasStackData returns a boolean if a field has been set.

### GetTotalRows

`func (o *AdoptedDeviceGridVODeviceVO) GetTotalRows() int64`

GetTotalRows returns the TotalRows field if non-nil, zero value otherwise.

### GetTotalRowsOk

`func (o *AdoptedDeviceGridVODeviceVO) GetTotalRowsOk() (*int64, bool)`

GetTotalRowsOk returns a tuple with the TotalRows field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalRows

`func (o *AdoptedDeviceGridVODeviceVO) SetTotalRows(v int64)`

SetTotalRows sets TotalRows field to given value.

### HasTotalRows

`func (o *AdoptedDeviceGridVODeviceVO) HasTotalRows() bool`

HasTotalRows returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


