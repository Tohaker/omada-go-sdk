# AdoptedDeviceGridVORebootScheduleDeviceInfo

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CurrentPage** | Pointer to **int32** | Current page number. | [optional] 
**CurrentSize** | Pointer to **int32** | Number of entries per page. | [optional] 
**Data** | Pointer to [**[]RebootScheduleDeviceInfo**](RebootScheduleDeviceInfo.md) | Items on the current page. | [optional] 
**MlagData** | Pointer to [**[]OswMlagDataVORebootScheduleDeviceInfo**](OswMlagDataVORebootScheduleDeviceInfo.md) | MLAG groups and their member devices. | [optional] 
**P2pGroupTotalRows** | Pointer to **int64** | Total number of devices in all P2P groups. | [optional] 
**StackData** | Pointer to [**[]OswStackDataVORebootScheduleDeviceInfo**](OswStackDataVORebootScheduleDeviceInfo.md) | Stack groups and their member devices. | [optional] 
**TotalRows** | Pointer to **int64** | Total rows of all items. | [optional] 

## Methods

### NewAdoptedDeviceGridVORebootScheduleDeviceInfo

`func NewAdoptedDeviceGridVORebootScheduleDeviceInfo() *AdoptedDeviceGridVORebootScheduleDeviceInfo`

NewAdoptedDeviceGridVORebootScheduleDeviceInfo instantiates a new AdoptedDeviceGridVORebootScheduleDeviceInfo object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAdoptedDeviceGridVORebootScheduleDeviceInfoWithDefaults

`func NewAdoptedDeviceGridVORebootScheduleDeviceInfoWithDefaults() *AdoptedDeviceGridVORebootScheduleDeviceInfo`

NewAdoptedDeviceGridVORebootScheduleDeviceInfoWithDefaults instantiates a new AdoptedDeviceGridVORebootScheduleDeviceInfo object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCurrentPage

`func (o *AdoptedDeviceGridVORebootScheduleDeviceInfo) GetCurrentPage() int32`

GetCurrentPage returns the CurrentPage field if non-nil, zero value otherwise.

### GetCurrentPageOk

`func (o *AdoptedDeviceGridVORebootScheduleDeviceInfo) GetCurrentPageOk() (*int32, bool)`

GetCurrentPageOk returns a tuple with the CurrentPage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCurrentPage

`func (o *AdoptedDeviceGridVORebootScheduleDeviceInfo) SetCurrentPage(v int32)`

SetCurrentPage sets CurrentPage field to given value.

### HasCurrentPage

`func (o *AdoptedDeviceGridVORebootScheduleDeviceInfo) HasCurrentPage() bool`

HasCurrentPage returns a boolean if a field has been set.

### GetCurrentSize

`func (o *AdoptedDeviceGridVORebootScheduleDeviceInfo) GetCurrentSize() int32`

GetCurrentSize returns the CurrentSize field if non-nil, zero value otherwise.

### GetCurrentSizeOk

`func (o *AdoptedDeviceGridVORebootScheduleDeviceInfo) GetCurrentSizeOk() (*int32, bool)`

GetCurrentSizeOk returns a tuple with the CurrentSize field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCurrentSize

`func (o *AdoptedDeviceGridVORebootScheduleDeviceInfo) SetCurrentSize(v int32)`

SetCurrentSize sets CurrentSize field to given value.

### HasCurrentSize

`func (o *AdoptedDeviceGridVORebootScheduleDeviceInfo) HasCurrentSize() bool`

HasCurrentSize returns a boolean if a field has been set.

### GetData

`func (o *AdoptedDeviceGridVORebootScheduleDeviceInfo) GetData() []RebootScheduleDeviceInfo`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *AdoptedDeviceGridVORebootScheduleDeviceInfo) GetDataOk() (*[]RebootScheduleDeviceInfo, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *AdoptedDeviceGridVORebootScheduleDeviceInfo) SetData(v []RebootScheduleDeviceInfo)`

SetData sets Data field to given value.

### HasData

`func (o *AdoptedDeviceGridVORebootScheduleDeviceInfo) HasData() bool`

HasData returns a boolean if a field has been set.

### GetMlagData

`func (o *AdoptedDeviceGridVORebootScheduleDeviceInfo) GetMlagData() []OswMlagDataVORebootScheduleDeviceInfo`

GetMlagData returns the MlagData field if non-nil, zero value otherwise.

### GetMlagDataOk

`func (o *AdoptedDeviceGridVORebootScheduleDeviceInfo) GetMlagDataOk() (*[]OswMlagDataVORebootScheduleDeviceInfo, bool)`

GetMlagDataOk returns a tuple with the MlagData field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMlagData

`func (o *AdoptedDeviceGridVORebootScheduleDeviceInfo) SetMlagData(v []OswMlagDataVORebootScheduleDeviceInfo)`

SetMlagData sets MlagData field to given value.

### HasMlagData

`func (o *AdoptedDeviceGridVORebootScheduleDeviceInfo) HasMlagData() bool`

HasMlagData returns a boolean if a field has been set.

### GetP2pGroupTotalRows

`func (o *AdoptedDeviceGridVORebootScheduleDeviceInfo) GetP2pGroupTotalRows() int64`

GetP2pGroupTotalRows returns the P2pGroupTotalRows field if non-nil, zero value otherwise.

### GetP2pGroupTotalRowsOk

`func (o *AdoptedDeviceGridVORebootScheduleDeviceInfo) GetP2pGroupTotalRowsOk() (*int64, bool)`

GetP2pGroupTotalRowsOk returns a tuple with the P2pGroupTotalRows field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetP2pGroupTotalRows

`func (o *AdoptedDeviceGridVORebootScheduleDeviceInfo) SetP2pGroupTotalRows(v int64)`

SetP2pGroupTotalRows sets P2pGroupTotalRows field to given value.

### HasP2pGroupTotalRows

`func (o *AdoptedDeviceGridVORebootScheduleDeviceInfo) HasP2pGroupTotalRows() bool`

HasP2pGroupTotalRows returns a boolean if a field has been set.

### GetStackData

`func (o *AdoptedDeviceGridVORebootScheduleDeviceInfo) GetStackData() []OswStackDataVORebootScheduleDeviceInfo`

GetStackData returns the StackData field if non-nil, zero value otherwise.

### GetStackDataOk

`func (o *AdoptedDeviceGridVORebootScheduleDeviceInfo) GetStackDataOk() (*[]OswStackDataVORebootScheduleDeviceInfo, bool)`

GetStackDataOk returns a tuple with the StackData field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStackData

`func (o *AdoptedDeviceGridVORebootScheduleDeviceInfo) SetStackData(v []OswStackDataVORebootScheduleDeviceInfo)`

SetStackData sets StackData field to given value.

### HasStackData

`func (o *AdoptedDeviceGridVORebootScheduleDeviceInfo) HasStackData() bool`

HasStackData returns a boolean if a field has been set.

### GetTotalRows

`func (o *AdoptedDeviceGridVORebootScheduleDeviceInfo) GetTotalRows() int64`

GetTotalRows returns the TotalRows field if non-nil, zero value otherwise.

### GetTotalRowsOk

`func (o *AdoptedDeviceGridVORebootScheduleDeviceInfo) GetTotalRowsOk() (*int64, bool)`

GetTotalRowsOk returns a tuple with the TotalRows field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalRows

`func (o *AdoptedDeviceGridVORebootScheduleDeviceInfo) SetTotalRows(v int64)`

SetTotalRows sets TotalRows field to given value.

### HasTotalRows

`func (o *AdoptedDeviceGridVORebootScheduleDeviceInfo) HasTotalRows() bool`

HasTotalRows returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


