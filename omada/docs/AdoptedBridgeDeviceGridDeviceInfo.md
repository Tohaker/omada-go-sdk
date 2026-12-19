# AdoptedBridgeDeviceGridDeviceInfo

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CurrentPage** | Pointer to **int32** | Current page number. | [optional] 
**CurrentSize** | Pointer to **int32** | Number of entries per page. | [optional] 
**Data** | Pointer to [**[]DeviceInfo**](DeviceInfo.md) | Items on the current page. | [optional] 
**P2pGroupTotalRows** | Pointer to **int64** | Total number of devices in all P2P groups. | [optional] 
**TotalRows** | Pointer to **int64** | Total rows of all items. | [optional] 

## Methods

### NewAdoptedBridgeDeviceGridDeviceInfo

`func NewAdoptedBridgeDeviceGridDeviceInfo() *AdoptedBridgeDeviceGridDeviceInfo`

NewAdoptedBridgeDeviceGridDeviceInfo instantiates a new AdoptedBridgeDeviceGridDeviceInfo object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAdoptedBridgeDeviceGridDeviceInfoWithDefaults

`func NewAdoptedBridgeDeviceGridDeviceInfoWithDefaults() *AdoptedBridgeDeviceGridDeviceInfo`

NewAdoptedBridgeDeviceGridDeviceInfoWithDefaults instantiates a new AdoptedBridgeDeviceGridDeviceInfo object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCurrentPage

`func (o *AdoptedBridgeDeviceGridDeviceInfo) GetCurrentPage() int32`

GetCurrentPage returns the CurrentPage field if non-nil, zero value otherwise.

### GetCurrentPageOk

`func (o *AdoptedBridgeDeviceGridDeviceInfo) GetCurrentPageOk() (*int32, bool)`

GetCurrentPageOk returns a tuple with the CurrentPage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCurrentPage

`func (o *AdoptedBridgeDeviceGridDeviceInfo) SetCurrentPage(v int32)`

SetCurrentPage sets CurrentPage field to given value.

### HasCurrentPage

`func (o *AdoptedBridgeDeviceGridDeviceInfo) HasCurrentPage() bool`

HasCurrentPage returns a boolean if a field has been set.

### GetCurrentSize

`func (o *AdoptedBridgeDeviceGridDeviceInfo) GetCurrentSize() int32`

GetCurrentSize returns the CurrentSize field if non-nil, zero value otherwise.

### GetCurrentSizeOk

`func (o *AdoptedBridgeDeviceGridDeviceInfo) GetCurrentSizeOk() (*int32, bool)`

GetCurrentSizeOk returns a tuple with the CurrentSize field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCurrentSize

`func (o *AdoptedBridgeDeviceGridDeviceInfo) SetCurrentSize(v int32)`

SetCurrentSize sets CurrentSize field to given value.

### HasCurrentSize

`func (o *AdoptedBridgeDeviceGridDeviceInfo) HasCurrentSize() bool`

HasCurrentSize returns a boolean if a field has been set.

### GetData

`func (o *AdoptedBridgeDeviceGridDeviceInfo) GetData() []DeviceInfo`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *AdoptedBridgeDeviceGridDeviceInfo) GetDataOk() (*[]DeviceInfo, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *AdoptedBridgeDeviceGridDeviceInfo) SetData(v []DeviceInfo)`

SetData sets Data field to given value.

### HasData

`func (o *AdoptedBridgeDeviceGridDeviceInfo) HasData() bool`

HasData returns a boolean if a field has been set.

### GetP2pGroupTotalRows

`func (o *AdoptedBridgeDeviceGridDeviceInfo) GetP2pGroupTotalRows() int64`

GetP2pGroupTotalRows returns the P2pGroupTotalRows field if non-nil, zero value otherwise.

### GetP2pGroupTotalRowsOk

`func (o *AdoptedBridgeDeviceGridDeviceInfo) GetP2pGroupTotalRowsOk() (*int64, bool)`

GetP2pGroupTotalRowsOk returns a tuple with the P2pGroupTotalRows field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetP2pGroupTotalRows

`func (o *AdoptedBridgeDeviceGridDeviceInfo) SetP2pGroupTotalRows(v int64)`

SetP2pGroupTotalRows sets P2pGroupTotalRows field to given value.

### HasP2pGroupTotalRows

`func (o *AdoptedBridgeDeviceGridDeviceInfo) HasP2pGroupTotalRows() bool`

HasP2pGroupTotalRows returns a boolean if a field has been set.

### GetTotalRows

`func (o *AdoptedBridgeDeviceGridDeviceInfo) GetTotalRows() int64`

GetTotalRows returns the TotalRows field if non-nil, zero value otherwise.

### GetTotalRowsOk

`func (o *AdoptedBridgeDeviceGridDeviceInfo) GetTotalRowsOk() (*int64, bool)`

GetTotalRowsOk returns a tuple with the TotalRows field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalRows

`func (o *AdoptedBridgeDeviceGridDeviceInfo) SetTotalRows(v int64)`

SetTotalRows sets TotalRows field to given value.

### HasTotalRows

`func (o *AdoptedBridgeDeviceGridDeviceInfo) HasTotalRows() bool`

HasTotalRows returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


