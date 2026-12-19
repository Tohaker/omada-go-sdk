# SelectSitesResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**SelectSites** | Pointer to [**[]SiteInfoOpenApiVO**](SiteInfoOpenApiVO.md) | Specified sites. Advance only | [optional] 
**SelectType** | Pointer to **int32** | 0: all sites (including future ones); 1: specified sites. Advance only | [optional] 

## Methods

### NewSelectSitesResponse

`func NewSelectSitesResponse() *SelectSitesResponse`

NewSelectSitesResponse instantiates a new SelectSitesResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSelectSitesResponseWithDefaults

`func NewSelectSitesResponseWithDefaults() *SelectSitesResponse`

NewSelectSitesResponseWithDefaults instantiates a new SelectSitesResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetSelectSites

`func (o *SelectSitesResponse) GetSelectSites() []SiteInfoOpenApiVO`

GetSelectSites returns the SelectSites field if non-nil, zero value otherwise.

### GetSelectSitesOk

`func (o *SelectSitesResponse) GetSelectSitesOk() (*[]SiteInfoOpenApiVO, bool)`

GetSelectSitesOk returns a tuple with the SelectSites field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSelectSites

`func (o *SelectSitesResponse) SetSelectSites(v []SiteInfoOpenApiVO)`

SetSelectSites sets SelectSites field to given value.

### HasSelectSites

`func (o *SelectSitesResponse) HasSelectSites() bool`

HasSelectSites returns a boolean if a field has been set.

### GetSelectType

`func (o *SelectSitesResponse) GetSelectType() int32`

GetSelectType returns the SelectType field if non-nil, zero value otherwise.

### GetSelectTypeOk

`func (o *SelectSitesResponse) GetSelectTypeOk() (*int32, bool)`

GetSelectTypeOk returns a tuple with the SelectType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSelectType

`func (o *SelectSitesResponse) SetSelectType(v int32)`

SetSelectType sets SelectType field to given value.

### HasSelectType

`func (o *SelectSitesResponse) HasSelectType() bool`

HasSelectType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


