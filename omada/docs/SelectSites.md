# SelectSites

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**SelectSiteIds** | Pointer to **[]string** | Specified site ids. Advance only | [optional] 
**SelectType** | Pointer to **int32** | 0: all sites (including future ones); 1: specified sites. Advance only | [optional] 

## Methods

### NewSelectSites

`func NewSelectSites() *SelectSites`

NewSelectSites instantiates a new SelectSites object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSelectSitesWithDefaults

`func NewSelectSitesWithDefaults() *SelectSites`

NewSelectSitesWithDefaults instantiates a new SelectSites object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetSelectSiteIds

`func (o *SelectSites) GetSelectSiteIds() []string`

GetSelectSiteIds returns the SelectSiteIds field if non-nil, zero value otherwise.

### GetSelectSiteIdsOk

`func (o *SelectSites) GetSelectSiteIdsOk() (*[]string, bool)`

GetSelectSiteIdsOk returns a tuple with the SelectSiteIds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSelectSiteIds

`func (o *SelectSites) SetSelectSiteIds(v []string)`

SetSelectSiteIds sets SelectSiteIds field to given value.

### HasSelectSiteIds

`func (o *SelectSites) HasSelectSiteIds() bool`

HasSelectSiteIds returns a boolean if a field has been set.

### GetSelectType

`func (o *SelectSites) GetSelectType() int32`

GetSelectType returns the SelectType field if non-nil, zero value otherwise.

### GetSelectTypeOk

`func (o *SelectSites) GetSelectTypeOk() (*int32, bool)`

GetSelectTypeOk returns a tuple with the SelectType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSelectType

`func (o *SelectSites) SetSelectType(v int32)`

SetSelectType sets SelectType field to given value.

### HasSelectType

`func (o *SelectSites) HasSelectType() bool`

HasSelectType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


