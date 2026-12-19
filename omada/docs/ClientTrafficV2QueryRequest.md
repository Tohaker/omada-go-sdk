# ClientTrafficV2QueryRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ClientTrafficFilters** | Pointer to [**[]ClientTrafficFilterOpenApiVO**](ClientTrafficFilterOpenApiVO.md) | Client traffic filtering condition | [optional] 
**End** | Pointer to **int64** | End timestamp, in seconds, such as 1682000000 | [optional] 
**Filters** | Pointer to **map[string]map[string]interface{}** | Filter conditions in key/value form. The map key is the filter field (supported field: family), and the map value is the filter value; an empty family value returns an empty result. | [optional] 
**Page** | Pointer to **int32** | Start from 1. Defaults to 1. | [optional] [default to 1]
**PageSize** | Pointer to **int32** | It should be within the range of 1–100. Defaults to 20. | [optional] [default to 20]
**Sorts** | Pointer to **map[string]string** | Sort rules in key/value form. The map key is a sortable field name, and the map value is the sort direction (asc or desc). | [optional] 
**Start** | Pointer to **int64** | Start timestamp, in seconds, such as 1682000000 | [optional] 

## Methods

### NewClientTrafficV2QueryRequest

`func NewClientTrafficV2QueryRequest() *ClientTrafficV2QueryRequest`

NewClientTrafficV2QueryRequest instantiates a new ClientTrafficV2QueryRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewClientTrafficV2QueryRequestWithDefaults

`func NewClientTrafficV2QueryRequestWithDefaults() *ClientTrafficV2QueryRequest`

NewClientTrafficV2QueryRequestWithDefaults instantiates a new ClientTrafficV2QueryRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetClientTrafficFilters

`func (o *ClientTrafficV2QueryRequest) GetClientTrafficFilters() []ClientTrafficFilterOpenApiVO`

GetClientTrafficFilters returns the ClientTrafficFilters field if non-nil, zero value otherwise.

### GetClientTrafficFiltersOk

`func (o *ClientTrafficV2QueryRequest) GetClientTrafficFiltersOk() (*[]ClientTrafficFilterOpenApiVO, bool)`

GetClientTrafficFiltersOk returns a tuple with the ClientTrafficFilters field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClientTrafficFilters

`func (o *ClientTrafficV2QueryRequest) SetClientTrafficFilters(v []ClientTrafficFilterOpenApiVO)`

SetClientTrafficFilters sets ClientTrafficFilters field to given value.

### HasClientTrafficFilters

`func (o *ClientTrafficV2QueryRequest) HasClientTrafficFilters() bool`

HasClientTrafficFilters returns a boolean if a field has been set.

### GetEnd

`func (o *ClientTrafficV2QueryRequest) GetEnd() int64`

GetEnd returns the End field if non-nil, zero value otherwise.

### GetEndOk

`func (o *ClientTrafficV2QueryRequest) GetEndOk() (*int64, bool)`

GetEndOk returns a tuple with the End field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnd

`func (o *ClientTrafficV2QueryRequest) SetEnd(v int64)`

SetEnd sets End field to given value.

### HasEnd

`func (o *ClientTrafficV2QueryRequest) HasEnd() bool`

HasEnd returns a boolean if a field has been set.

### GetFilters

`func (o *ClientTrafficV2QueryRequest) GetFilters() map[string]map[string]interface{}`

GetFilters returns the Filters field if non-nil, zero value otherwise.

### GetFiltersOk

`func (o *ClientTrafficV2QueryRequest) GetFiltersOk() (*map[string]map[string]interface{}, bool)`

GetFiltersOk returns a tuple with the Filters field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFilters

`func (o *ClientTrafficV2QueryRequest) SetFilters(v map[string]map[string]interface{})`

SetFilters sets Filters field to given value.

### HasFilters

`func (o *ClientTrafficV2QueryRequest) HasFilters() bool`

HasFilters returns a boolean if a field has been set.

### GetPage

`func (o *ClientTrafficV2QueryRequest) GetPage() int32`

GetPage returns the Page field if non-nil, zero value otherwise.

### GetPageOk

`func (o *ClientTrafficV2QueryRequest) GetPageOk() (*int32, bool)`

GetPageOk returns a tuple with the Page field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPage

`func (o *ClientTrafficV2QueryRequest) SetPage(v int32)`

SetPage sets Page field to given value.

### HasPage

`func (o *ClientTrafficV2QueryRequest) HasPage() bool`

HasPage returns a boolean if a field has been set.

### GetPageSize

`func (o *ClientTrafficV2QueryRequest) GetPageSize() int32`

GetPageSize returns the PageSize field if non-nil, zero value otherwise.

### GetPageSizeOk

`func (o *ClientTrafficV2QueryRequest) GetPageSizeOk() (*int32, bool)`

GetPageSizeOk returns a tuple with the PageSize field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPageSize

`func (o *ClientTrafficV2QueryRequest) SetPageSize(v int32)`

SetPageSize sets PageSize field to given value.

### HasPageSize

`func (o *ClientTrafficV2QueryRequest) HasPageSize() bool`

HasPageSize returns a boolean if a field has been set.

### GetSorts

`func (o *ClientTrafficV2QueryRequest) GetSorts() map[string]string`

GetSorts returns the Sorts field if non-nil, zero value otherwise.

### GetSortsOk

`func (o *ClientTrafficV2QueryRequest) GetSortsOk() (*map[string]string, bool)`

GetSortsOk returns a tuple with the Sorts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSorts

`func (o *ClientTrafficV2QueryRequest) SetSorts(v map[string]string)`

SetSorts sets Sorts field to given value.

### HasSorts

`func (o *ClientTrafficV2QueryRequest) HasSorts() bool`

HasSorts returns a boolean if a field has been set.

### GetStart

`func (o *ClientTrafficV2QueryRequest) GetStart() int64`

GetStart returns the Start field if non-nil, zero value otherwise.

### GetStartOk

`func (o *ClientTrafficV2QueryRequest) GetStartOk() (*int64, bool)`

GetStartOk returns a tuple with the Start field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStart

`func (o *ClientTrafficV2QueryRequest) SetStart(v int64)`

SetStart sets Start field to given value.

### HasStart

`func (o *ClientTrafficV2QueryRequest) HasStart() bool`

HasStart returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


