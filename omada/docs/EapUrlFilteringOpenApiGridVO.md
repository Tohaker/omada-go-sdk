# EapUrlFilteringOpenApiGridVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CurrentPage** | Pointer to **int32** | Current page number. | [optional] 
**CurrentSize** | Pointer to **int32** | Number of entries per page. | [optional] 
**Data** | Pointer to [**[]EapQueryUrlFilteringOpenApiVO**](EapQueryUrlFilteringOpenApiVO.md) | Items on the current page. | [optional] 
**TotalRows** | Pointer to **int64** | Total rows of all items. | [optional] 

## Methods

### NewEapUrlFilteringOpenApiGridVO

`func NewEapUrlFilteringOpenApiGridVO() *EapUrlFilteringOpenApiGridVO`

NewEapUrlFilteringOpenApiGridVO instantiates a new EapUrlFilteringOpenApiGridVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEapUrlFilteringOpenApiGridVOWithDefaults

`func NewEapUrlFilteringOpenApiGridVOWithDefaults() *EapUrlFilteringOpenApiGridVO`

NewEapUrlFilteringOpenApiGridVOWithDefaults instantiates a new EapUrlFilteringOpenApiGridVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCurrentPage

`func (o *EapUrlFilteringOpenApiGridVO) GetCurrentPage() int32`

GetCurrentPage returns the CurrentPage field if non-nil, zero value otherwise.

### GetCurrentPageOk

`func (o *EapUrlFilteringOpenApiGridVO) GetCurrentPageOk() (*int32, bool)`

GetCurrentPageOk returns a tuple with the CurrentPage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCurrentPage

`func (o *EapUrlFilteringOpenApiGridVO) SetCurrentPage(v int32)`

SetCurrentPage sets CurrentPage field to given value.

### HasCurrentPage

`func (o *EapUrlFilteringOpenApiGridVO) HasCurrentPage() bool`

HasCurrentPage returns a boolean if a field has been set.

### GetCurrentSize

`func (o *EapUrlFilteringOpenApiGridVO) GetCurrentSize() int32`

GetCurrentSize returns the CurrentSize field if non-nil, zero value otherwise.

### GetCurrentSizeOk

`func (o *EapUrlFilteringOpenApiGridVO) GetCurrentSizeOk() (*int32, bool)`

GetCurrentSizeOk returns a tuple with the CurrentSize field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCurrentSize

`func (o *EapUrlFilteringOpenApiGridVO) SetCurrentSize(v int32)`

SetCurrentSize sets CurrentSize field to given value.

### HasCurrentSize

`func (o *EapUrlFilteringOpenApiGridVO) HasCurrentSize() bool`

HasCurrentSize returns a boolean if a field has been set.

### GetData

`func (o *EapUrlFilteringOpenApiGridVO) GetData() []EapQueryUrlFilteringOpenApiVO`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *EapUrlFilteringOpenApiGridVO) GetDataOk() (*[]EapQueryUrlFilteringOpenApiVO, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *EapUrlFilteringOpenApiGridVO) SetData(v []EapQueryUrlFilteringOpenApiVO)`

SetData sets Data field to given value.

### HasData

`func (o *EapUrlFilteringOpenApiGridVO) HasData() bool`

HasData returns a boolean if a field has been set.

### GetTotalRows

`func (o *EapUrlFilteringOpenApiGridVO) GetTotalRows() int64`

GetTotalRows returns the TotalRows field if non-nil, zero value otherwise.

### GetTotalRowsOk

`func (o *EapUrlFilteringOpenApiGridVO) GetTotalRowsOk() (*int64, bool)`

GetTotalRowsOk returns a tuple with the TotalRows field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalRows

`func (o *EapUrlFilteringOpenApiGridVO) SetTotalRows(v int64)`

SetTotalRows sets TotalRows field to given value.

### HasTotalRows

`func (o *EapUrlFilteringOpenApiGridVO) HasTotalRows() bool`

HasTotalRows returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


