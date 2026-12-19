# DeviceHealthDetailBatchQueryVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**End** | **int64** | End timestamp, in milliseconds, such as 1749600000000 | 
**Filters** | Pointer to **map[string]map[string]interface{}** | Filter conditions in key/value form. The map key is a filterable field name; the map value is the required filter condition. | [optional] 
**Macs** | Pointer to **[]string** | Device MAC list to filter. If absent, all devices of the site are included. | [optional] 
**Page** | Pointer to **int32** | Start from 1. Defaults to 1. | [optional] [default to 1]
**PageSize** | Pointer to **int32** | It should be within the range of 1–1000. Defaults to 20. | [optional] [default to 20]
**SearchField** | Pointer to **string** | The search fields separated by commas, for example \&quot;clientMac,clientName\&quot;. When null, the default search fields are used. | [optional] 
**SearchKey** | Pointer to **string** | Look for a specific piece of data. | [optional] 
**Sorts** | Pointer to **map[string]string** | Sort rules in key/value form. The map key is a sortable field name; the map value is asc or desc. | [optional] 
**Start** | **int64** | Start timestamp, in milliseconds, such as 1749513600000 | 

## Methods

### NewDeviceHealthDetailBatchQueryVO

`func NewDeviceHealthDetailBatchQueryVO(end int64, start int64, ) *DeviceHealthDetailBatchQueryVO`

NewDeviceHealthDetailBatchQueryVO instantiates a new DeviceHealthDetailBatchQueryVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDeviceHealthDetailBatchQueryVOWithDefaults

`func NewDeviceHealthDetailBatchQueryVOWithDefaults() *DeviceHealthDetailBatchQueryVO`

NewDeviceHealthDetailBatchQueryVOWithDefaults instantiates a new DeviceHealthDetailBatchQueryVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetEnd

`func (o *DeviceHealthDetailBatchQueryVO) GetEnd() int64`

GetEnd returns the End field if non-nil, zero value otherwise.

### GetEndOk

`func (o *DeviceHealthDetailBatchQueryVO) GetEndOk() (*int64, bool)`

GetEndOk returns a tuple with the End field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnd

`func (o *DeviceHealthDetailBatchQueryVO) SetEnd(v int64)`

SetEnd sets End field to given value.


### GetFilters

`func (o *DeviceHealthDetailBatchQueryVO) GetFilters() map[string]map[string]interface{}`

GetFilters returns the Filters field if non-nil, zero value otherwise.

### GetFiltersOk

`func (o *DeviceHealthDetailBatchQueryVO) GetFiltersOk() (*map[string]map[string]interface{}, bool)`

GetFiltersOk returns a tuple with the Filters field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFilters

`func (o *DeviceHealthDetailBatchQueryVO) SetFilters(v map[string]map[string]interface{})`

SetFilters sets Filters field to given value.

### HasFilters

`func (o *DeviceHealthDetailBatchQueryVO) HasFilters() bool`

HasFilters returns a boolean if a field has been set.

### GetMacs

`func (o *DeviceHealthDetailBatchQueryVO) GetMacs() []string`

GetMacs returns the Macs field if non-nil, zero value otherwise.

### GetMacsOk

`func (o *DeviceHealthDetailBatchQueryVO) GetMacsOk() (*[]string, bool)`

GetMacsOk returns a tuple with the Macs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMacs

`func (o *DeviceHealthDetailBatchQueryVO) SetMacs(v []string)`

SetMacs sets Macs field to given value.

### HasMacs

`func (o *DeviceHealthDetailBatchQueryVO) HasMacs() bool`

HasMacs returns a boolean if a field has been set.

### GetPage

`func (o *DeviceHealthDetailBatchQueryVO) GetPage() int32`

GetPage returns the Page field if non-nil, zero value otherwise.

### GetPageOk

`func (o *DeviceHealthDetailBatchQueryVO) GetPageOk() (*int32, bool)`

GetPageOk returns a tuple with the Page field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPage

`func (o *DeviceHealthDetailBatchQueryVO) SetPage(v int32)`

SetPage sets Page field to given value.

### HasPage

`func (o *DeviceHealthDetailBatchQueryVO) HasPage() bool`

HasPage returns a boolean if a field has been set.

### GetPageSize

`func (o *DeviceHealthDetailBatchQueryVO) GetPageSize() int32`

GetPageSize returns the PageSize field if non-nil, zero value otherwise.

### GetPageSizeOk

`func (o *DeviceHealthDetailBatchQueryVO) GetPageSizeOk() (*int32, bool)`

GetPageSizeOk returns a tuple with the PageSize field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPageSize

`func (o *DeviceHealthDetailBatchQueryVO) SetPageSize(v int32)`

SetPageSize sets PageSize field to given value.

### HasPageSize

`func (o *DeviceHealthDetailBatchQueryVO) HasPageSize() bool`

HasPageSize returns a boolean if a field has been set.

### GetSearchField

`func (o *DeviceHealthDetailBatchQueryVO) GetSearchField() string`

GetSearchField returns the SearchField field if non-nil, zero value otherwise.

### GetSearchFieldOk

`func (o *DeviceHealthDetailBatchQueryVO) GetSearchFieldOk() (*string, bool)`

GetSearchFieldOk returns a tuple with the SearchField field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSearchField

`func (o *DeviceHealthDetailBatchQueryVO) SetSearchField(v string)`

SetSearchField sets SearchField field to given value.

### HasSearchField

`func (o *DeviceHealthDetailBatchQueryVO) HasSearchField() bool`

HasSearchField returns a boolean if a field has been set.

### GetSearchKey

`func (o *DeviceHealthDetailBatchQueryVO) GetSearchKey() string`

GetSearchKey returns the SearchKey field if non-nil, zero value otherwise.

### GetSearchKeyOk

`func (o *DeviceHealthDetailBatchQueryVO) GetSearchKeyOk() (*string, bool)`

GetSearchKeyOk returns a tuple with the SearchKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSearchKey

`func (o *DeviceHealthDetailBatchQueryVO) SetSearchKey(v string)`

SetSearchKey sets SearchKey field to given value.

### HasSearchKey

`func (o *DeviceHealthDetailBatchQueryVO) HasSearchKey() bool`

HasSearchKey returns a boolean if a field has been set.

### GetSorts

`func (o *DeviceHealthDetailBatchQueryVO) GetSorts() map[string]string`

GetSorts returns the Sorts field if non-nil, zero value otherwise.

### GetSortsOk

`func (o *DeviceHealthDetailBatchQueryVO) GetSortsOk() (*map[string]string, bool)`

GetSortsOk returns a tuple with the Sorts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSorts

`func (o *DeviceHealthDetailBatchQueryVO) SetSorts(v map[string]string)`

SetSorts sets Sorts field to given value.

### HasSorts

`func (o *DeviceHealthDetailBatchQueryVO) HasSorts() bool`

HasSorts returns a boolean if a field has been set.

### GetStart

`func (o *DeviceHealthDetailBatchQueryVO) GetStart() int64`

GetStart returns the Start field if non-nil, zero value otherwise.

### GetStartOk

`func (o *DeviceHealthDetailBatchQueryVO) GetStartOk() (*int64, bool)`

GetStartOk returns a tuple with the Start field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStart

`func (o *DeviceHealthDetailBatchQueryVO) SetStart(v int64)`

SetStart sets Start field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


