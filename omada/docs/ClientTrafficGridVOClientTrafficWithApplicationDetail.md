# ClientTrafficGridVOClientTrafficWithApplicationDetail

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ClientTrafficFilters** | Pointer to [**[]ClientTrafficFilterOpenApiVO**](ClientTrafficFilterOpenApiVO.md) | Client traffic filtering condition | [optional] 
**CurrentPage** | Pointer to **int32** | Current page number. | [optional] 
**CurrentSize** | Pointer to **int32** | Number of entries per page. | [optional] 
**Data** | Pointer to [**[]ClientTrafficWithApplicationDetail**](ClientTrafficWithApplicationDetail.md) | Items on the current page. | [optional] 
**TotalRows** | Pointer to **int64** | Total rows of all items. | [optional] 

## Methods

### NewClientTrafficGridVOClientTrafficWithApplicationDetail

`func NewClientTrafficGridVOClientTrafficWithApplicationDetail() *ClientTrafficGridVOClientTrafficWithApplicationDetail`

NewClientTrafficGridVOClientTrafficWithApplicationDetail instantiates a new ClientTrafficGridVOClientTrafficWithApplicationDetail object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewClientTrafficGridVOClientTrafficWithApplicationDetailWithDefaults

`func NewClientTrafficGridVOClientTrafficWithApplicationDetailWithDefaults() *ClientTrafficGridVOClientTrafficWithApplicationDetail`

NewClientTrafficGridVOClientTrafficWithApplicationDetailWithDefaults instantiates a new ClientTrafficGridVOClientTrafficWithApplicationDetail object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetClientTrafficFilters

`func (o *ClientTrafficGridVOClientTrafficWithApplicationDetail) GetClientTrafficFilters() []ClientTrafficFilterOpenApiVO`

GetClientTrafficFilters returns the ClientTrafficFilters field if non-nil, zero value otherwise.

### GetClientTrafficFiltersOk

`func (o *ClientTrafficGridVOClientTrafficWithApplicationDetail) GetClientTrafficFiltersOk() (*[]ClientTrafficFilterOpenApiVO, bool)`

GetClientTrafficFiltersOk returns a tuple with the ClientTrafficFilters field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClientTrafficFilters

`func (o *ClientTrafficGridVOClientTrafficWithApplicationDetail) SetClientTrafficFilters(v []ClientTrafficFilterOpenApiVO)`

SetClientTrafficFilters sets ClientTrafficFilters field to given value.

### HasClientTrafficFilters

`func (o *ClientTrafficGridVOClientTrafficWithApplicationDetail) HasClientTrafficFilters() bool`

HasClientTrafficFilters returns a boolean if a field has been set.

### GetCurrentPage

`func (o *ClientTrafficGridVOClientTrafficWithApplicationDetail) GetCurrentPage() int32`

GetCurrentPage returns the CurrentPage field if non-nil, zero value otherwise.

### GetCurrentPageOk

`func (o *ClientTrafficGridVOClientTrafficWithApplicationDetail) GetCurrentPageOk() (*int32, bool)`

GetCurrentPageOk returns a tuple with the CurrentPage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCurrentPage

`func (o *ClientTrafficGridVOClientTrafficWithApplicationDetail) SetCurrentPage(v int32)`

SetCurrentPage sets CurrentPage field to given value.

### HasCurrentPage

`func (o *ClientTrafficGridVOClientTrafficWithApplicationDetail) HasCurrentPage() bool`

HasCurrentPage returns a boolean if a field has been set.

### GetCurrentSize

`func (o *ClientTrafficGridVOClientTrafficWithApplicationDetail) GetCurrentSize() int32`

GetCurrentSize returns the CurrentSize field if non-nil, zero value otherwise.

### GetCurrentSizeOk

`func (o *ClientTrafficGridVOClientTrafficWithApplicationDetail) GetCurrentSizeOk() (*int32, bool)`

GetCurrentSizeOk returns a tuple with the CurrentSize field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCurrentSize

`func (o *ClientTrafficGridVOClientTrafficWithApplicationDetail) SetCurrentSize(v int32)`

SetCurrentSize sets CurrentSize field to given value.

### HasCurrentSize

`func (o *ClientTrafficGridVOClientTrafficWithApplicationDetail) HasCurrentSize() bool`

HasCurrentSize returns a boolean if a field has been set.

### GetData

`func (o *ClientTrafficGridVOClientTrafficWithApplicationDetail) GetData() []ClientTrafficWithApplicationDetail`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *ClientTrafficGridVOClientTrafficWithApplicationDetail) GetDataOk() (*[]ClientTrafficWithApplicationDetail, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *ClientTrafficGridVOClientTrafficWithApplicationDetail) SetData(v []ClientTrafficWithApplicationDetail)`

SetData sets Data field to given value.

### HasData

`func (o *ClientTrafficGridVOClientTrafficWithApplicationDetail) HasData() bool`

HasData returns a boolean if a field has been set.

### GetTotalRows

`func (o *ClientTrafficGridVOClientTrafficWithApplicationDetail) GetTotalRows() int64`

GetTotalRows returns the TotalRows field if non-nil, zero value otherwise.

### GetTotalRowsOk

`func (o *ClientTrafficGridVOClientTrafficWithApplicationDetail) GetTotalRowsOk() (*int64, bool)`

GetTotalRowsOk returns a tuple with the TotalRows field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalRows

`func (o *ClientTrafficGridVOClientTrafficWithApplicationDetail) SetTotalRows(v int64)`

SetTotalRows sets TotalRows field to given value.

### HasTotalRows

`func (o *ClientTrafficGridVOClientTrafficWithApplicationDetail) HasTotalRows() bool`

HasTotalRows returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


