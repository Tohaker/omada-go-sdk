# DeleteGlobalThreatOpenApiVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ThreatIds** | Pointer to [**[]SiteTimeIdOpenApiVO**](SiteTimeIdOpenApiVO.md) | The global view needs to pass in a site ID. | [optional] 

## Methods

### NewDeleteGlobalThreatOpenApiVO

`func NewDeleteGlobalThreatOpenApiVO() *DeleteGlobalThreatOpenApiVO`

NewDeleteGlobalThreatOpenApiVO instantiates a new DeleteGlobalThreatOpenApiVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDeleteGlobalThreatOpenApiVOWithDefaults

`func NewDeleteGlobalThreatOpenApiVOWithDefaults() *DeleteGlobalThreatOpenApiVO`

NewDeleteGlobalThreatOpenApiVOWithDefaults instantiates a new DeleteGlobalThreatOpenApiVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetThreatIds

`func (o *DeleteGlobalThreatOpenApiVO) GetThreatIds() []SiteTimeIdOpenApiVO`

GetThreatIds returns the ThreatIds field if non-nil, zero value otherwise.

### GetThreatIdsOk

`func (o *DeleteGlobalThreatOpenApiVO) GetThreatIdsOk() (*[]SiteTimeIdOpenApiVO, bool)`

GetThreatIdsOk returns a tuple with the ThreatIds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetThreatIds

`func (o *DeleteGlobalThreatOpenApiVO) SetThreatIds(v []SiteTimeIdOpenApiVO)`

SetThreatIds sets ThreatIds field to given value.

### HasThreatIds

`func (o *DeleteGlobalThreatOpenApiVO) HasThreatIds() bool`

HasThreatIds returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


