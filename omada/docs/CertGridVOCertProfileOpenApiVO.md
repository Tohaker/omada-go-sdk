# CertGridVOCertProfileOpenApiVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Statistic** | Pointer to [**CertStatVO**](CertStatVO.md) |  | [optional] 
**CurrentPage** | Pointer to **int32** | Current page number. | [optional] 
**CurrentSize** | Pointer to **int32** | Number of entries per page. | [optional] 
**Data** | Pointer to [**[]CertProfileOpenApiVO**](CertProfileOpenApiVO.md) | Items on the current page. | [optional] 
**TotalCount** | Pointer to **int64** | Total sites of current controller. | [optional] 
**TotalRows** | Pointer to **int64** | Total rows of all items. | [optional] 

## Methods

### NewCertGridVOCertProfileOpenApiVO

`func NewCertGridVOCertProfileOpenApiVO() *CertGridVOCertProfileOpenApiVO`

NewCertGridVOCertProfileOpenApiVO instantiates a new CertGridVOCertProfileOpenApiVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCertGridVOCertProfileOpenApiVOWithDefaults

`func NewCertGridVOCertProfileOpenApiVOWithDefaults() *CertGridVOCertProfileOpenApiVO`

NewCertGridVOCertProfileOpenApiVOWithDefaults instantiates a new CertGridVOCertProfileOpenApiVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetStatistic

`func (o *CertGridVOCertProfileOpenApiVO) GetStatistic() CertStatVO`

GetStatistic returns the Statistic field if non-nil, zero value otherwise.

### GetStatisticOk

`func (o *CertGridVOCertProfileOpenApiVO) GetStatisticOk() (*CertStatVO, bool)`

GetStatisticOk returns a tuple with the Statistic field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatistic

`func (o *CertGridVOCertProfileOpenApiVO) SetStatistic(v CertStatVO)`

SetStatistic sets Statistic field to given value.

### HasStatistic

`func (o *CertGridVOCertProfileOpenApiVO) HasStatistic() bool`

HasStatistic returns a boolean if a field has been set.

### GetCurrentPage

`func (o *CertGridVOCertProfileOpenApiVO) GetCurrentPage() int32`

GetCurrentPage returns the CurrentPage field if non-nil, zero value otherwise.

### GetCurrentPageOk

`func (o *CertGridVOCertProfileOpenApiVO) GetCurrentPageOk() (*int32, bool)`

GetCurrentPageOk returns a tuple with the CurrentPage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCurrentPage

`func (o *CertGridVOCertProfileOpenApiVO) SetCurrentPage(v int32)`

SetCurrentPage sets CurrentPage field to given value.

### HasCurrentPage

`func (o *CertGridVOCertProfileOpenApiVO) HasCurrentPage() bool`

HasCurrentPage returns a boolean if a field has been set.

### GetCurrentSize

`func (o *CertGridVOCertProfileOpenApiVO) GetCurrentSize() int32`

GetCurrentSize returns the CurrentSize field if non-nil, zero value otherwise.

### GetCurrentSizeOk

`func (o *CertGridVOCertProfileOpenApiVO) GetCurrentSizeOk() (*int32, bool)`

GetCurrentSizeOk returns a tuple with the CurrentSize field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCurrentSize

`func (o *CertGridVOCertProfileOpenApiVO) SetCurrentSize(v int32)`

SetCurrentSize sets CurrentSize field to given value.

### HasCurrentSize

`func (o *CertGridVOCertProfileOpenApiVO) HasCurrentSize() bool`

HasCurrentSize returns a boolean if a field has been set.

### GetData

`func (o *CertGridVOCertProfileOpenApiVO) GetData() []CertProfileOpenApiVO`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *CertGridVOCertProfileOpenApiVO) GetDataOk() (*[]CertProfileOpenApiVO, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *CertGridVOCertProfileOpenApiVO) SetData(v []CertProfileOpenApiVO)`

SetData sets Data field to given value.

### HasData

`func (o *CertGridVOCertProfileOpenApiVO) HasData() bool`

HasData returns a boolean if a field has been set.

### GetTotalCount

`func (o *CertGridVOCertProfileOpenApiVO) GetTotalCount() int64`

GetTotalCount returns the TotalCount field if non-nil, zero value otherwise.

### GetTotalCountOk

`func (o *CertGridVOCertProfileOpenApiVO) GetTotalCountOk() (*int64, bool)`

GetTotalCountOk returns a tuple with the TotalCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalCount

`func (o *CertGridVOCertProfileOpenApiVO) SetTotalCount(v int64)`

SetTotalCount sets TotalCount field to given value.

### HasTotalCount

`func (o *CertGridVOCertProfileOpenApiVO) HasTotalCount() bool`

HasTotalCount returns a boolean if a field has been set.

### GetTotalRows

`func (o *CertGridVOCertProfileOpenApiVO) GetTotalRows() int64`

GetTotalRows returns the TotalRows field if non-nil, zero value otherwise.

### GetTotalRowsOk

`func (o *CertGridVOCertProfileOpenApiVO) GetTotalRowsOk() (*int64, bool)`

GetTotalRowsOk returns a tuple with the TotalRows field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalRows

`func (o *CertGridVOCertProfileOpenApiVO) SetTotalRows(v int64)`

SetTotalRows sets TotalRows field to given value.

### HasTotalRows

`func (o *CertGridVOCertProfileOpenApiVO) HasTotalRows() bool`

HasTotalRows returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


